#!/usr/bin/env python3
"""Generate a sing-box-only Go overlay; never modify the shared Go toolchain."""
import argparse
import json
from pathlib import Path
import subprocess

parser = argparse.ArgumentParser()
parser.add_argument('--go', required=True)
parser.add_argument('--out', required=True)
args = parser.parse_args()
root = Path(subprocess.check_output([args.go, 'env', 'GOROOT'], text=True).strip()).resolve()
source = root / 'src/crypto/internal/fips140/aes/gcm'
out = Path(args.out).resolve()
out.mkdir(parents=True, exist_ok=True)
replacements = {}

def change(name, edits):
    text = (source / name).read_text()
    for old, new in edits:
        if text.count(old) != 1:
            raise SystemExit('ZXSEC overlay: unsupported Go source in ' + name + '; review before enabling acceleration')
        text = text.replace(old, new, 1)
    dst = out / name
    dst.write_text(text)
    replacements[str(source / name)] = str(dst)

change('gcm.go', [('\tgcmPlatformData\n', '\tgcmPlatformData\n\tzxsec *zxSecState\n')])
change('gcm_asm.go', [
    ('func initGCM(g *GCM) {\n\tif !supportsAESGCM {\n\t\treturn',
     'func initGCM(g *GCM) {\n\tif !supportsAESGCM {\n\t\tg.zxsec = newZXSecState(g)\n\t\treturn'),
    ('\t\tsealGeneric(out, g, nonce, plaintext, data)',
     '\t\tif g.zxsec != nil {\n\t\t\tif handled, _ := g.zxsec.crypt(g, out, nonce, plaintext, data, false); handled { return }\n\t\t}\n\t\tsealGeneric(out, g, nonce, plaintext, data)'),
    ('\t\treturn openGeneric(out, g, nonce, ciphertext, data)',
     '\t\tif g.zxsec != nil {\n\t\t\tif handled, valid := g.zxsec.crypt(g, out, nonce, ciphertext, data, true); handled {\n\t\t\t\tif !valid { return errOpen }; return nil\n\t\t\t}\n\t\t}\n\t\treturn openGeneric(out, g, nonce, ciphertext, data)'),
])
for name in ['zxsec_linux_arm64.go', 'zxsec_stub.go']:
    dst = out / name
    dst.write_text((Path(__file__).parent / name).read_text())
    replacements[str(source / name)] = str(dst)
(out / 'overlay.json').write_text(json.dumps({'Replace': replacements}, indent=2) + '\n')
