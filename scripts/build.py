#!/usr/bin/env python3
"""Build a new, unsigned Windows release. Never fetch or bundle external sprite assets by default."""
import argparse, hashlib, json, os, pathlib, shutil, subprocess, tempfile, zipfile
p=argparse.ArgumentParser();p.add_argument('--dev-old-go',action='store_true',help='Private diagnostics only; not a public release');p.add_argument('--output',default='dist');p.add_argument('--approved-sprites',type=pathlib.Path,help='Optional reviewed, rights-cleared local pack with manifest.json');p.add_argument('--remote-sprite-source','--private-sprite-source',dest='private_sprite_source',type=pathlib.Path,help='Pinned upstream Git checkout; embeds hashes, not artwork');a=p.parse_args()
if a.approved_sprites and a.private_sprite_source:raise SystemExit('Choose only one sprite source')
if a.dev_old_go and a.private_sprite_source:raise SystemExit('Private diagnostics must stay offline')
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
 if a.private_sprite_source:
  src=a.private_sprite_source.resolve()
  pinned='c0542f7c51215d9672439012838c99f520596cbd'
  if subprocess.check_output(['git','-C',str(src),'rev-parse','HEAD'],text=True).strip()!=pinned:raise SystemExit('Unexpected sprite revision')
  rel='sprites/pokemon/versions/generation-v/black-white/'
  for i in range(1,650):
   path=rel+str(i)+'.png'
   # Read the committed blob, never a mutable checkout file or symlink target.
   entry=subprocess.check_output(['git','-C',str(src),'ls-tree','HEAD','--',path],text=True).strip()
   if not entry:continue
   if not entry.startswith('100644 blob '):raise SystemExit('Unexpected sprite tree entry')
   raw=subprocess.check_output(['git','-C',str(src),'show','HEAD:'+path])
   if not 0<len(raw)<=512*1024 or raw[:8]!=b'\x89PNG\r\n\x1a\n':raise SystemExit('Invalid sprite blob')
   manifest[str(i)]=hashlib.sha256(raw).hexdigest()
  if len(manifest)!=649:raise SystemExit('Incomplete sprite manifest: '+str(len(manifest)))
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
 build(tracker,'./cmd/swarm',"-X 'pokemmo-companion/internal/sprites.TrustedSprites="+packed+"'"+(" -X main.privateDiagnostic=true" if a.dev_old_go else "")+(" -X pokemmo-companion/internal/sprites.RemoteSprites=true" if a.private_sprite_source else ""))
 reg=[{'id':'swarm','name':'Swarm Tracker','executable':'Swarm Tracker.exe','default_enabled':True,'sha256':hashlib.sha256(tracker.read_bytes()).hexdigest()}]
 build(stage/'PokeMMO Companion.exe','./cmd/launcher',"-X 'pokemmo-companion/internal/security.TrustedAddons="+json.dumps(reg,separators=(',',':'))+"'")
 (swarm/'addon.json').write_text(json.dumps(reg[0],indent=2)+'\n')
 (stage/'VERSION.txt').write_text('v0.2.0\n'+version+'\n'+('PRIVATE DIAGNOSTIC ONLY - unsupported compiler\n' if a.dev_old_go else 'Unsigned beta; Windows runtime checks still required\n'))
 for f in ('README.md','SECURITY.md','PRIVACY.md','RELEASE.md','CHANGELOG.md','LICENSE','THIRD_PARTY_NOTICES.md','CODE_SIGNING.md','WINDOWS_TESTS.md','PUBLIC_RELEASE.md'):
  shutil.copy2(root/f,stage/f)
 goroot=pathlib.Path(subprocess.check_output(['go','env','GOROOT'],env=env,text=True).strip())
 notices=stage/'licenses';notices.mkdir()
 for f in ('LICENSE','PATENTS'):
  shutil.copy2(goroot/f,notices/('Go-'+f+'.txt'))
 # Source is reviewed independently in the official repository.
 name='PokeMMO_Companion_v0.2.0_'+('PRIVATE_Diagnostic' if a.dev_old_go else 'Windows')+'.zip'
 z=output/name
 with zipfile.ZipFile(z,'w',zipfile.ZIP_DEFLATED) as archive:
  for f in sorted(stage.rglob('*')):
   if f.is_file():archive.write(f,f.relative_to(stage))
 with zipfile.ZipFile(z) as archive:
  assert archive.testzip() is None
 (output/(name+'.sha256')).write_text(hashlib.sha256(z.read_bytes()).hexdigest()+'  '+name+'\n')
 print(z)
