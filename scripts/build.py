#!/usr/bin/env python3
"""Build a new, unsigned Windows release. Never fetch external sprite assets."""
import argparse, hashlib, json, os, pathlib, shutil, subprocess, tempfile, zipfile
p=argparse.ArgumentParser();p.add_argument('--dev-old-go',action='store_true',help='Private diagnostics only; not a public release');p.add_argument('--output',default='dist');p.add_argument('--approved-sprites',type=pathlib.Path,help='Optional reviewed, rights-cleared local pack with manifest.json');a=p.parse_args()
root=pathlib.Path(__file__).resolve().parents[1];os.chdir(root)
env=dict(os.environ,GOTOOLCHAIN='local',GOTELEMETRY='off',CGO_ENABLED='0',GOFLAGS='',GOWORK='off')
version=subprocess.check_output(['go','env','GOVERSION'],env=env,text=True).strip()
if not a.dev_old_go and version!='go1.27.4':raise SystemExit('Release requires reviewed Go 1.27.4; update the pin when newer security fixes are released.')
# The toolchain used is printed and included in the output. Old-toolchain builds are marked private.
print('Building with',version,flush=True)
def run(*args,**kw):subprocess.run(args,check=True,env=env,**kw)
run('go','test','./...')
output=pathlib.Path(a.output).resolve();output.mkdir(parents=True,exist_ok=True)
with tempfile.TemporaryDirectory() as t:
 stage=pathlib.Path(t);swarm=stage/'addons'/'swarm';swarm.mkdir(parents=True)
 manifest={}
 if a.approved_sprites:
  src=a.approved_sprites.resolve(); manifest=json.loads((src/'manifest.json').read_text()); dest=swarm/'sprites';dest.mkdir()
  for k,digest in manifest.items():
   if not k.isdecimal() or not 1<=int(k)<=649 or str(int(k))!=k:raise SystemExit('Invalid species ID')
   raw=(src/(k+'.png')).read_bytes()
   if len(raw)>512*1024 or hashlib.sha256(raw).hexdigest()!=digest:raise SystemExit('Sprite hash or size mismatch')
   (dest/(k+'.png')).write_bytes(raw)
 windows=dict(env,GOOS='windows',GOARCH='amd64')
 def build(target,package,extra=''):
  flags='-s -w -H=windowsgui '+extra
  subprocess.run(['go','build','-trimpath','-buildvcs=false','-ldflags',flags,'-o',str(target),package],check=True,env=windows)
 tracker=swarm/'Swarm Tracker.exe'
 packed=json.dumps(manifest,separators=(',',':')) if manifest else ""
 build(tracker,'./cmd/swarm',"-X 'pokemmo-companion/internal/sprites.TrustedSprites="+packed+"'"+(" -X main.privateDiagnostic=true" if a.dev_old_go else ""))
 reg=[{'id':'swarm','name':'Swarm Tracker','executable':'Swarm Tracker.exe','default_enabled':True,'sha256':hashlib.sha256(tracker.read_bytes()).hexdigest()}]
 build(stage/'PokeMMO Companion.exe','./cmd/launcher',"-X 'pokemmo-companion/internal/security.TrustedAddons="+json.dumps(reg,separators=(',',':'))+"'")
 (swarm/'addon.json').write_text(json.dumps(reg[0],indent=2)+'\n')
 (stage/'VERSION.txt').write_text('v0.1.21\n'+version+'\n'+('PRIVATE DIAGNOSTIC ONLY - unsupported compiler\n' if a.dev_old_go else 'Unsigned release candidate; Windows runtime checks still required\n'))
 for f in ('README.md','SECURITY.md','PRIVACY.md','RELEASE.md','CHANGELOG.md'):
  shutil.copy2(root/f,stage/f)
 # Source is included separately so its provenance can be independently reviewed.
 name='PokeMMO_Companion_v0.1.21_'+('PRIVATE_Diagnostic' if a.dev_old_go else 'Windows_RC')+'.zip'
 z=output/name
 with zipfile.ZipFile(z,'w',zipfile.ZIP_DEFLATED) as archive:
  for f in sorted(stage.rglob('*')):
   if f.is_file():archive.write(f,f.relative_to(stage))
 with zipfile.ZipFile(z) as archive:
  assert archive.testzip() is None
 (output/(name+'.sha256')).write_text(hashlib.sha256(z.read_bytes()).hexdigest()+'  '+name+'\n')
 print(z)
