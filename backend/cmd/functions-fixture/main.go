// This offline operator tool never opens a listener, reads credentials, starts
// a process, accepts source bytes or grants a host qualification.
package main

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/artifact"
	fn "superso.io/core/internal/modules/functions/runtime"
)

const handler = `import {createHash} from 'node:crypto';
export async function handler(input,ctx){
  if(!/^[a-f0-9]{64}$/.test(input.challenge))throw Error('challenge');
  const ids=[ctx.project_id,ctx.function_id,ctx.deployment_id,ctx.execution_id];
  const digest=createHash('sha256').update(['superso.fixture.v1',input.challenge,...ids].join('|')).digest('hex');
  const result={ids,digest};
  if(input.ai===true){
    const payload={messages:[{role:'user',content:'qualification'}]};
    const a=await ctx.ai.chat(input.operation_id,payload);
    const b=await ctx.ai.chat(input.operation_id,payload);
    if(JSON.stringify(a)!==JSON.stringify(b))throw Error('replay');
    result.reply=a;
  }
  return result;
}
`

var runtimeID = regexp.MustCompile(`^[a-z][a-z0-9.-]{2,79}$`)
var challengeID = regexp.MustCompile(`^[0-9a-f]{64}$`)

func bundle(id string) ([]byte, error) {
	if !runtimeID.MatchString(id) {
		return nil, fn.ErrSource
	}
	m, _ := json.Marshal(fn.SourceManifest{RuntimeID: id, Protocol: fn.Protocol, EntryPoint: "handler.mjs", DependencyManifest: "package.json", Lockfile: "package-lock.json"})
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for _, f := range []struct{ name, body string }{
		{"manifest.json", string(m)}, {"handler.mjs", handler},
		{"package.json", `{"name":"fixture","version":"1.0.0","type":"module","dependencies":{}}`},
		{"package-lock.json", `{"lockfileVersion":3,"packages":{"":{"name":"fixture","version":"1.0.0"}}}`},
	} {
		h := &zip.FileHeader{Name: f.name, Method: zip.Store}
		h.SetMode(0444)
		w, e := z.CreateHeader(h)
		if e != nil {
			return nil, e
		}
		if _, e = io.WriteString(w, f.body); e != nil {
			return nil, e
		}
	}
	if e := z.Close(); e != nil {
		return nil, e
	}
	files, e := artifact.ValidateZIP(buf.Bytes())
	if e != nil {
		return nil, e
	}
	if _, e = fn.ValidateSource(files["manifest.json"], files, "javascript", id); e != nil {
		return nil, e
	}
	return buf.Bytes(), nil
}
func check(args []string, reader io.Reader) bool {
	if len(args) != 5 || !challengeID.MatchString(args[0]) {
		return false
	}
	raw, err := io.ReadAll(io.LimitReader(reader, 4097))
	if err != nil || fn.ValidateJSON(raw, 4096) != nil {
		return false
	}
	var v struct {
		IDs    []string `json:"ids"`
		Digest string   `json:"digest"`
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || len(fields) != 2 || fields["ids"] == nil || fields["digest"] == nil || json.Unmarshal(raw, &v) != nil || len(v.IDs) != 4 {
		return false
	}
	text := "superso.fixture.v1|" + args[0]
	for i, id := range v.IDs {
		parsed, e := uuid.Parse(id)
		if e != nil || parsed == uuid.Nil || parsed.String() != id || id != args[i+1] {
			return false
		}
		text += "|" + id
	}
	return v.Digest == artifact.Digest([]byte(text))
}
func main() {
	a := os.Args[1:]
	switch {
	case len(a) == 2 && a[0] == "source":
		data, e := bundle(a[1])
		if e != nil {
			os.Exit(65)
		}
		if n, e := os.Stdout.Write(data); e != nil || n != len(data) {
			os.Exit(74)
		}
	case len(a) == 1 && a[0] == "input":
		b := make([]byte, 32)
		if _, e := rand.Read(b); e != nil {
			os.Exit(74)
		}
		if json.NewEncoder(os.Stdout).Encode(map[string]string{"challenge": hex.EncodeToString(b)}) != nil {
			os.Exit(74)
		}
	case len(a) == 6 && a[0] == "check":
		if !check(a[1:], os.Stdin) {
			os.Exit(65)
		}
		fmt.Println("Fixture output matches challenge and execution scope. VM identity requires independent evidence.")
	default:
		fmt.Fprintln(os.Stderr, "functions-fixture source RUNTIME | input | check CHALLENGE PROJECT FUNCTION DEPLOYMENT EXECUTION < output.json")
		os.Exit(64)
	}
}
