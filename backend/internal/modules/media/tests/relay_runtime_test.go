package tests

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/pion/stun"
	"github.com/pion/turn/v2"
	"github.com/pion/webrtc/v3"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/service"
)

func TestLoopbackRelayOnlySFU(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host, viewer := newUser(t, e, a, "host"), newUser(t, e, a, "viewer")
	session := createLiveSession(t, e, a, host, nil)
	pub := mustJoin(t, e, a, session.ID, host, nil)
	sub := mustJoin(t, e, a, session.ID, viewer, nil)
	socket, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer socket.Close()
	addr := socket.LocalAddr().String()
	shared := uuid.NewString()
	auth := func(user, realm string, src net.Addr) ([]byte, bool) {
		exp, id, ok := strings.Cut(user, ":")
		sec, err := strconv.ParseInt(exp, 10, 64)
		if !ok || err != nil || sec <= time.Now().Unix() || id != sub.Participant.ID.String() {
			return nil, false
		}
		mac := hmac.New(sha1.New, []byte(shared))
		mac.Write([]byte(user))
		return turn.GenerateAuthKey(user, realm, base64.StdEncoding.EncodeToString(mac.Sum(nil))), true
	}
	server, err := turn.NewServer(turn.ServerConfig{Realm: "media.test", AuthHandler: auth, PacketConnConfigs: []turn.PacketConnConfig{{PacketConn: socket,
		PermissionHandler:     func(_ net.Addr, peer net.IP) bool { return peer.IsLoopback() },
		RelayAddressGenerator: &turn.RelayAddressGeneratorStatic{RelayAddress: net.IPv4(127, 0, 0, 1), Address: "127.0.0.1"}}}})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	url := "turn:" + addr + "?transport=udp"
	settings := &model.MediaSettings{STUNURLs: []string{"stun:" + addr}, TURNEnabled: true, TURNUrl: &url, TURNSecret: &shared}
	config := service.ExpiringICEServersFor(settings, sub.Participant.ID)
	if len(config) != 2 || config[1].Credential == "" {
		t.Fatal("missing TURN settings")
	}
	sc, err := stun.Dial("udp4", strings.TrimPrefix(config[0].URLs[0], "stun:"))
	if err != nil {
		t.Fatal(err)
	}
	defer sc.Close()
	mapped := make(chan bool, 1)
	if err := sc.Do(stun.MustBuild(stun.TransactionID, stun.BindingRequest), func(ev stun.Event) {
		var bound stun.XORMappedAddress
		mapped <- ev.Error == nil && bound.GetFrom(ev.Message) == nil && bound.IP.IsLoopback() && bound.Port != 0
	}); err != nil || !<-mapped {
		t.Fatal("STUN binding failed", err)
	}
	if _, ok := auth("1:"+sub.Participant.ID.String(), "media.test", nil); ok {
		t.Fatal("expired identity allowed")
	}
	relay := config[1]
	viewerPC := dialWithICE(t, e, a, session.ID, "subscriber", sub.Token, webrtc.Configuration{ICETransportPolicy: webrtc.ICETransportPolicyRelay, ICEServers: []webrtc.ICEServer{{URLs: relay.URLs, Username: relay.Username, Credential: relay.Credential}}})
	defer viewerPC.close()
	sender := publish(t, dialSignal(t, e, a, session.ID, "publisher", pub.Token), [][3]string{{"voice", "main", "microphone"}, {"video", "main", "camera"}})
	defer func() { sender.halt(); sender.close() }()
	waitFor(t, 15*time.Second, "TURN-relayed room tracks", func() bool { return viewerPC.count("voice") > 5 && viewerPC.count("video") > 5 })
	pair, err := viewerPC.pc.GetReceivers()[0].Transport().ICETransport().GetSelectedCandidatePair()
	if err != nil || pair == nil || pair.Local.Typ != webrtc.ICECandidateTypeRelay {
		t.Fatal("selected path was not TURN", err)
	}
	viewerPC.close()
	waitFor(t, 6*time.Second, "TURN allocation release", func() bool { return server.AllocationCount() == 0 })
}
