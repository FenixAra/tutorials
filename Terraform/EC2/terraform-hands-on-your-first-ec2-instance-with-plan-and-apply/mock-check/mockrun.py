# Usage: mockrun.py <workdir> <terraform args...>
import os; os.environ.setdefault("MOTO_ACCOUNT_ID", "111122223333")
# Starts moto in-process, runs terraform against it with fake creds.
import os, subprocess, sys
os_env_set = None
from moto.server import ThreadedMotoServer
s = ThreadedMotoServer(ip_address="127.0.0.1", port=5057, verbose=False)
s.start()
env = dict(os.environ, AWS_ACCESS_KEY_ID="mock", AWS_SECRET_ACCESS_KEY="mock",
           AWS_ENDPOINT_URL="http://127.0.0.1:5057", TF_IN_AUTOMATION="", NO_COLOR="1")
try:
    r = subprocess.run(["terraform", "-chdir=" + sys.argv[1]] + sys.argv[2:] , env=env)
finally:
    s.stop()
sys.exit(r.returncode)
