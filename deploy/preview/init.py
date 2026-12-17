"""Create a new private preview configuration outside the source tree."""
from pathlib import Path
from secrets import token_urlsafe, token_hex
import os
import sys

os.umask(0o077)
directory = Path(sys.argv[1])
directory.mkdir(mode=0o700, parents=True, exist_ok=True)
if any((directory / name).exists() for name in ('.env','bootstrap.txt')):
    sys.exit('Existing configuration preserved')
accounts = 'admin manager student student2 courier courier2 courier3 terminal terminal2'.split()
with (directory / 'bootstrap.txt').open('x') as f:
    for user in accounts:
        print(user, token_urlsafe(18), file=f)
with (directory / '.env').open('x') as f:
    for name in ['JWT_KEY','MYSQL_PASSWORD','MYSQL_ROOT_PASSWORD']:
        print(name+'='+token_hex(32), file=f)
    for name in ['AMAP_WEB_KEY','AMAP_JS_CODE']:
        print(name+'='+os.getenv(name,''), file=f)
