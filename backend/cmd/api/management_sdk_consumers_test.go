package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"superso.io/core/internal/management"
)

// Explicit opt-in: cached official SDK/tooling only. This is a local RC consumer
// contract test with synthetic owner approval, not stage/fresh-agent acceptance.
func TestManagementOfficialSDKConsumersAgainstFixtureHTTP(t *testing.T) {
	if os.Getenv("SUPERSO_MANAGEMENT_SDK_CONSUMERS") != "1" {
		t.Skip("explicit local SDK consumer qualification opt-in required")
	}
	f := newCompositeManagementFixture(t)
	root := "/Users/abdullahi/Desktop/superso_live"
	for _, tool := range []string{"node", "npm", "flutter", "dart"} {
		if _, e := exec.LookPath(tool); e != nil {
			t.Fatal("required cached SDK tooling unavailable")
		}
	}
	scratch := filepath.Join(root, ".run", "management-sdk-consumers")
	if e := os.MkdirAll(scratch, 0700); e != nil {
		t.Fatal("consumer scratch unavailable")
	}
	work, e := os.MkdirTemp(scratch, "consumer-")
	if e != nil {
		t.Fatal("consumer scratch unavailable")
	}
	// Retain scripts/build metadata for reproduction; none contain grant/project
	// values. No fixture secrets are written to these consumer directories.
	clean := []string{"LANG=C", "CI=true", "DART_SUPPRESS_ANALYTICS=true", "FLUTTER_SUPPRESS_ANALYTICS=true"}
	for _, key := range []string{"PATH", "HOME", "TMPDIR", "PUB_CACHE"} {
		if value, ok := os.LookupEnv(key); ok {
			clean = append(clean, key+"="+value)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	runTool := func(dir, label string, env []string, args ...string) []byte {
		t.Helper()
		cmd := exec.CommandContext(ctx, args[0], args[1:]...)
		cmd.Dir = dir
		cmd.Env = env
		out, e := cmd.CombinedOutput()
		if e != nil {
			t.Fatalf("%s failed (output suppressed to protect process credentials)", label)
		}
		return out
	}
	write := func(path, body string) {
		t.Helper()
		if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
			t.Fatal("consumer directory unavailable")
		}
		if e := os.WriteFile(path, []byte(body), 0600); e != nil {
			t.Fatal("consumer script unavailable")
		}
	}
	artifacts := filepath.Join(work, "artifacts")
	if e = os.MkdirAll(artifacts, 0700); e != nil {
		t.Fatal("consumer artifacts unavailable")
	}
	runTool(filepath.Join(root, "supersosdk"), "official local JS build", clean, "npm", "run", "build")
	packed := runTool(filepath.Join(root, "supersosdk"), "official local JS pack", clean, "npm", "pack", "--ignore-scripts", "--json", "--pack-destination", artifacts)
	var packs []struct {
		Filename string `json:"filename"`
	}
	if json.Unmarshal(packed, &packs) != nil || len(packs) != 1 || filepath.Base(packs[0].Filename) != packs[0].Filename {
		t.Fatal("local package metadata invalid")
	}
	js := filepath.Join(work, "javascript")
	write(filepath.Join(js, "package.json"), `{"private":true,"type":"module"}`)
	write(filepath.Join(js, "empty.npmrc"), "")
	write(filepath.Join(js, "empty-global.npmrc"), "")
	write(filepath.Join(js, "consumer.mjs"), managementJavaScriptConsumer)
	runTool(js, "offline clean JS consumer installation", clean, "npm", "install", "--offline", "--ignore-scripts", "--no-audit", "--no-fund", "--userconfig", filepath.Join(js, "empty.npmrc"), "--globalconfig", filepath.Join(js, "empty-global.npmrc"), filepath.Join(artifacts, packs[0].Filename))
	dartDir := filepath.Join(work, "dart")
	write(filepath.Join(dartDir, "pubspec.yaml"), "name: superso_local_management_consumer\nenvironment:\n  sdk: '>=3.8.0 <4.0.0'\ndependencies:\n  flutter:\n    sdk: flutter\n  superso_flutter_sdk:\n    path: "+filepath.Join(root, "superso_flutter_sdk")+"\n")
	write(filepath.Join(dartDir, "bin", "consumer.dart"), managementDartConsumer)
	runTool(dartDir, "offline clean Dart consumer resolution", clean, "flutter", "pub", "get", "--offline")
	scopes := []string{"configuration.read", "configuration.plan", "configuration.apply", "collections.read", "collections.write", "rules.read", "rules.write", "rules.deploy", "indexes.read", "indexes.write", "policies.read", "security.read", "security.weaken", "resources.delete", "operations.read", "audit.read"}
	token := f.grant(t, scopes)
	listener, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal("fixture listener unavailable")
	}
	serverDone := make(chan error, 1)
	go func() { serverDone <- f.app.Listener(listener) }()
	pumpDone := make(chan struct{})
	pumpErr := make(chan string, 1)
	failPump := func(message string) {
		select {
		case pumpErr <- message:
		default:
		}
	}
	go func() {
		defer close(pumpDone)
		tick := time.NewTicker(40 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			}
			var raw []byte
			e := f.db.QueryRowContext(ctx, `SELECT p.document FROM management_plans p WHERE p.project_id=$1 AND NOT EXISTS(SELECT 1 FROM management_approvals a WHERE a.plan_id=p.id) ORDER BY p.created_at LIMIT 1`, f.project).Scan(&raw)
			if e == nil {
				var plan management.Plan
				if json.Unmarshal(raw, &plan) != nil {
					failPump("owner fixture plan decoding failed")
					return
				}
				// Human owner review is simulated here in Go only. No owner JWT/session or
				// approval-generation capability is given to either SDK child process.
				if _, e = f.coordinator.ConfirmOwner(ctx, f.owner, f.project, plan.ID, plan.Digest, plan.BaseRevision, "synthetic-sdk-owner-confirmation"); e != nil {
					failPump("synthetic owner confirmation failed")
					return
				}
			} else if !errors.Is(e, sql.ErrNoRows) {
				if ctx.Err() == nil {
					failPump("owner fixture query failed")
				}
				return
			}
			if _, e = f.coordinator.RunOnce(ctx); e != nil {
				if ctx.Err() == nil {
					failPump("fixture prepared worker failed")
				}
				return
			}
		}
	}()
	t.Cleanup(func() {
		cancel()
		shutdownCtx, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		if e := f.app.ShutdownWithContext(shutdownCtx); e != nil {
			t.Error("fixture HTTP shutdown failed")
		}
		select {
		case <-serverDone:
		case <-shutdownCtx.Done():
			t.Error("fixture HTTP listener did not join")
		}
		select {
		case <-pumpDone:
		case <-shutdownCtx.Done():
			t.Error("fixture worker did not join")
		}
	})
	childEnv := append(append([]string{}, clean...), "SDK_CONSUMER_BASE=http://"+listener.Addr().String()+"/v1", "SDK_CONSUMER_PROJECT="+f.project.String(), "SDK_CONSUMER_GRANT="+token)
	for _, consumer := range []struct {
		label, dir string
		args       []string
	}{{"javascript", js, []string{"node", "consumer.mjs"}}, {"dart", dartDir, []string{"dart", "run", "bin/consumer.dart"}}} {
		cmd := exec.CommandContext(ctx, consumer.args[0], consumer.args[1:]...)
		cmd.Dir = consumer.dir
		cmd.Env = childEnv
		out, e := cmd.CombinedOutput()
		if e != nil {
			phase := "unknown"
			for _, known := range []string{"pull", "plan", "approval", "apply", "poll", "index", "audit", "verify"} {
				if strings.TrimSpace(string(out)) == "SDK_CONSUMER_FAILED "+known {
					phase = known
				}
			}
			t.Fatalf("%s consumer failed at %s (other output suppressed)", consumer.label, phase)
		}
		if !bytes.Equal(bytes.TrimSpace(out), []byte("SDK_CONSUMER_OK "+consumer.label)) {
			t.Fatal("consumer produced unexpected output; suppressed")
		}
		select {
		case message := <-pumpErr:
			t.Fatal(message)
		default:
		}
		t.Log(consumer.label + ": official local RC consumer completed actual fixture plan/approval/apply/physical-index/config/audit/verify")
	}
	var verified int
	if e = f.db.QueryRowContext(ctx, `SELECT count(*) FROM db_indexes WHERE project_id=$1 AND state='ready' AND physical_verified AND generation=1`, f.project).Scan(&verified); e != nil || verified != 2 {
		t.Fatal("actual fixture physical index evidence incomplete")
	}
	if e = f.db.QueryRowContext(ctx, `SELECT count(*) FROM db_index_jobs WHERE project_id=$1 AND state='completed'`, f.project).Scan(&verified); e != nil || verified != 2 {
		t.Fatal("actual fixture index retirement evidence incomplete")
	}
	if e = f.db.QueryRowContext(ctx, `SELECT count(*) FROM management_approvals WHERE project_id=$1 AND approver_id=$2`, f.project, f.owner).Scan(&verified); e != nil || verified != 2 {
		t.Fatal("separate synthetic owner approval evidence incomplete")
	}
	if e = filepath.WalkDir(work, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return errors.New("consumer artifact inspection failed")
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return errors.New("consumer artifact inspection failed")
		}
		if bytes.Contains(data, []byte(token)) || bytes.Contains(data, []byte(f.project.String())) {
			return errors.New("synthetic management credential or project leaked into consumer artifacts")
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
}

const managementJavaScriptConsumer = `import {SupersoManagement} from 'supersosdk/management';
import {randomUUID} from 'node:crypto';
const pause=()=>new Promise(r=>setTimeout(r,100));let phase='pull';
try {
 const projectId=process.env.SDK_CONSUMER_PROJECT;
 const sdk=new SupersoManagement({baseUrl:process.env.SDK_CONSUMER_BASE,projectId,credentialProvider:()=>({projectId,accessToken:process.env.SDK_CONSUMER_GRANT})});
 const pulled=await sdk.configuration.pull();const original=pulled.data;const base=original.baseline.project_revision;const path='sdk_node';
 const desired={...original,collections:[...(original.collections??[]),{path}],rules:[...(original.rules??[]),{scope:'ref:'+path,rules:{read:'auth',write:'auth'},deploy:true}],indexes:[...(original.indexes??[]),{collection_id:'ref:'+path,name:'by_title',index_type:'single_field',fields:[{field:'title',type:'string',order:'ASC'}]}]};
 phase='plan';const planned=await sdk.configuration.plan({configuration:desired,base_revision:base},{idempotencyKey:randomUUID()});const plan=planned.data;
 phase='approval';let approval;for(let n=0;n<150;n++){const got=(await sdk.configuration.getApproval(plan.id)).data;approval=got.approval??(got.id?got:undefined);if(approval)break;await pause();}if(!approval)throw Error();
 phase='apply';let operation=(await sdk.configuration.apply(plan.id,approval.id,{ifMatch:JSON.stringify(base),idempotencyKey:randomUUID()})).data;
 phase='poll';for(let n=0;n<300&&operation.state!=='succeeded';n++){if(['failed','cancelled','recovery_required'].includes(operation.state))throw Error();await pause();operation=(await sdk.operations.get(operation.id??operation.operation_id)).data;}if(operation.state!=='succeeded'||operation.phase!=='retired')throw Error();
 phase='index';const collection=(await sdk.database.collections.list({path})).data.items.find(c=>c.path===path);if(!collection)throw Error();const indexes=(await sdk.database.indexes.list({collection_id:collection.id})).data.items;const index=indexes.find(i=>i.name==='by_title');if(!index)throw Error();const status=(await sdk.database.indexes.status(index.id)).data;if(!status.physical_verified||status.generation!=='1'||status.state!=='ready')throw Error();
 phase='audit';if((await sdk.audit.list()).data.items.length===0)throw Error();
 phase='verify';const after=(await sdk.configuration.pull()).data;if(after.base_url!==original.base_url)throw Error();const result=(await sdk.configuration.verify(after.baseline.digest,operation.id??operation.operation_id)).data;if(!result.converged)throw Error();
 console.log('SDK_CONSUMER_OK javascript');
}catch{console.error('SDK_CONSUMER_FAILED '+phase);process.exitCode=1;}
`

const managementDartConsumer = `import 'dart:io';
import 'dart:convert';
import 'dart:math';
import 'package:superso_flutter_sdk/superso_management.dart';
String uuid(){final r=Random.secure();final b=List<int>.generate(16,(_)=>r.nextInt(256));b[6]=(b[6]&15)|64;b[8]=(b[8]&63)|128;final h=b.map((x)=>x.toRadixString(16).padLeft(2,'0')).join();return '${h.substring(0,8)}-${h.substring(8,12)}-${h.substring(12,16)}-${h.substring(16,20)}-${h.substring(20)}';}
Future<void> main()async{var phase='pull';try{
 final project=Platform.environment['SDK_CONSUMER_PROJECT']!;final sdk=SupersoManagement(baseUrl:Platform.environment['SDK_CONSUMER_BASE']!,projectId:project,credentialProvider:()=>ManagementCredential(projectId:project,accessToken:Platform.environment['SDK_CONSUMER_GRANT']!));
 final original=(await sdk.configuration.pull()).data.toJson();final base=(original['baseline'] as Map)['project_revision'] as String;const path='sdk_dart';
 final desired=ManagementConfiguration({...original,'collections':[...?original['collections'] as List?,{'path':path}],'rules':[...?original['rules'] as List?,{'scope':'ref:$path','rules':{'read':'auth','write':'auth'},'deploy':true}],'indexes':[...?original['indexes'] as List?,{'collection_id':'ref:$path','name':'by_title','index_type':'single_field','fields':[{'field':'title','type':'string','order':'ASC'}]}]});
 phase='plan';final plan=(await sdk.configuration.plan(configuration:desired,baseRevision:base,options:ManagementWorkflowOptions(idempotencyKey:uuid()))).data;
 phase='approval';ManagementApproval? approval;for(var n=0;n<150;n++){approval=(await sdk.configuration.getApproval(plan.id)).data.approval;if(approval!=null)break;await Future<void>.delayed(const Duration(milliseconds:100));}if(approval==null)throw StateError('approval');
 phase='apply';var operation=(await sdk.configuration.apply(plan.id,approval.id,ManagementWorkflowOptions(ifMatch:jsonEncode(base),idempotencyKey:uuid()))).data;
 phase='poll';for(var n=0;n<300&&operation.state!='succeeded';n++){if(['failed','cancelled','recovery_required'].contains(operation.state))throw StateError('operation');await Future<void>.delayed(const Duration(milliseconds:100));operation=(await sdk.operations.get(operation.id)).data;}if(operation.state!='succeeded'||operation.phase!='retired')throw StateError('incomplete');
 phase='index';final collection=(await sdk.database.collections.list(path:path)).data.items.firstWhere((v)=>v.string('path')==path);final index=(await sdk.database.indexes.list(collectionId:collection.id)).data.items.firstWhere((v)=>v.string('name')=='by_title');final status=(await sdk.database.indexes.status(index.id)).data;if(status.fields['physical_verified']!=true||status.generation!='1'||status.state!='ready')throw StateError('physical');
 phase='audit';if((await sdk.audit.list()).data.items.isEmpty)throw StateError('audit');
 phase='verify';final after=(await sdk.configuration.pull()).data.toJson();if(after['base_url']!=original['base_url'])throw StateError('base');final verified=(await sdk.configuration.verify((after['baseline'] as Map)['digest'] as String,operationId:operation.id)).data;if(!verified.converged)throw StateError('verify');
 stdout.writeln('SDK_CONSUMER_OK dart');
 }catch(_){stderr.writeln('SDK_CONSUMER_FAILED $phase');exitCode=1;}}
`
