import type { FunctionsSourceManifest } from '../../../services/functions.service';
export interface SourceFile {path:string;content:string}
export function safeSourcePath(path:string):boolean {
  const parts=path.split('/');
  return path.length>0&&new TextEncoder().encode(path).length<=200&&parts.length<=20&&parts.every(p=>p!==''&&p!=='.'&&p!=='..'&&p.trim()===p&&!p.endsWith('.')&&!/^\.env(?:\.|$)/i.test(p))&&!/[\\:\x00-\x1f]/.test(path)&&!/^\//.test(path)&&!/(?:^|\/)(?:superso|\.superso)(?:\/|$)/i.test(path)&&!/(?:\.zip|\.tar|\.gz|\.tgz|\.bz2|\.xz|\.7z|\.rar|\.pem|\.key|\.p12|\.pfx)$/i.test(path)&&!/(?:^|\/)(?:id_rsa|id_ed25519|id_ecdsa)$/i.test(path);
}
function crc32(bytes:Uint8Array):number {let crc=0xffffffff;for(const byte of bytes){crc^=byte;for(let i=0;i<8;i++)crc=(crc>>>1)^((crc&1)?0xedb88320:0);}return(crc^0xffffffff)>>>0;}
/** Store-only ZIP; source content is never evaluated or imported by the dashboard. */
export function packageSource(files:SourceFile[],manifest:FunctionsSourceManifest):Uint8Array<ArrayBuffer> {
  if(files.length<1||files.length>1999)throw new Error('Provide 1–1,999 source files.');
  const names=new Set<string>(),exactNames=new Set<string>(),nodes=new Map<string,{name:string;kind:'file'|'directory'}>();const all=[...files,{path:'manifest.json',content:JSON.stringify(manifest)}];
  const encoder=new TextEncoder(),locals:Uint8Array[]=[],central:Uint8Array[]=[];let offset=0,total=0;
  for(const file of all){
    if(!safeSourcePath(file.path)||names.has(file.path.toLowerCase()))throw new Error('Use unique safe relative file paths; credential files and nested archives are prohibited.');
    names.add(file.path.toLowerCase());exactNames.add(file.path);
    const parts=file.path.split('/');
    for(let index=0;index<parts.length;index++){
      const nodeName=parts.slice(0,index+1).join('/'),key=nodeName.toLowerCase(),kind=index===parts.length-1?'file':'directory';
      const prior=nodes.get(key);if(prior&&(prior.name!==nodeName||prior.kind!==kind))throw new Error('Source paths contain a file/directory or case collision.');nodes.set(key,{name:nodeName,kind});
    }
    const name=encoder.encode(file.path),body=encoder.encode(file.content);total+=body.length;
    if(total>10*1024*1024)throw new Error('The editor archive exceeds 10 MiB.');
    const checksum=crc32(body),local=new Uint8Array(30+name.length+body.length),v=new DataView(local.buffer);
    v.setUint32(0,0x04034b50,true);v.setUint16(4,20,true);v.setUint16(6,0x800,true);v.setUint32(14,checksum,true);v.setUint32(18,body.length,true);v.setUint32(22,body.length,true);v.setUint16(26,name.length,true);local.set(name,30);local.set(body,30+name.length);locals.push(local);
    const dir=new Uint8Array(46+name.length),d=new DataView(dir.buffer);d.setUint32(0,0x02014b50,true);d.setUint16(4,0x314,true);d.setUint16(6,20,true);d.setUint16(8,0x800,true);d.setUint32(16,checksum,true);d.setUint32(20,body.length,true);d.setUint32(24,body.length,true);d.setUint16(28,name.length,true);d.setUint32(38,(0o100600<<16)>>>0,true);d.setUint32(42,offset,true);dir.set(name,46);central.push(dir);offset+=local.length;
  }
  for(const path of [manifest.entry_point,manifest.dependency_manifest,manifest.lockfile])if(!exactNames.has(path))throw new Error(`Add the manifest file ${path} before saving.`);
  const centralSize=central.reduce((n,x)=>n+x.length,0),bytes=new Uint8Array(offset+centralSize+22);let index=0;for(const part of [...locals,...central]){bytes.set(part,index);index+=part.length;}
  const end=new DataView(bytes.buffer,index);end.setUint32(0,0x06054b50,true);end.setUint16(8,all.length,true);end.setUint16(10,all.length,true);end.setUint32(12,centralSize,true);end.setUint32(16,offset,true);
  if(bytes.length>10*1024*1024)throw new Error('The archive exceeds 10 MiB.');return bytes;
}
export async function sha256(blob:Blob):Promise<string> {return [...new Uint8Array(await crypto.subtle.digest('SHA-256',await blob.arrayBuffer()))].map(x=>x.toString(16).padStart(2,'0')).join('');}
