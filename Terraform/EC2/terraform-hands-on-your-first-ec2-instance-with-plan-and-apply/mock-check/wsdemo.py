import os, subprocess, sys, boto3
os.environ["MOTO_ACCOUNT_ID"]="111122223333"
from moto.server import ThreadedMotoServer
s = ThreadedMotoServer(ip_address="127.0.0.1", port=5059, verbose=False); s.start()
ep="http://127.0.0.1:5059"
env = dict(os.environ, AWS_ACCESS_KEY_ID="mock", AWS_SECRET_ACCESS_KEY="mock", AWS_ENDPOINT_URL=ep, NO_COLOR="1")
b3=boto3.client("s3",endpoint_url=ep,region_name="ap-south-1",aws_access_key_id="mock",aws_secret_access_key="mock")
B="tfstate-111122223333-ap-south-1"
b3.create_bucket(Bucket=B,CreateBucketConfiguration={"LocationConstraint":"ap-south-1"})
root=sys.argv[1]
def tf(d,*a):
    print("\n$ terraform", " ".join(a), " [", d, "]", flush=True)
    subprocess.run(["terraform","-chdir="+root+"/"+d,*a],env=env)
def keys(): print("KEYS", [o["Key"] for o in b3.list_objects_v2(Bucket=B).get("Contents",[])], flush=True)
try:
    w="workspaces"
    tf(w,"init","-input=false","-no-color","-backend-config=use_path_style=true")
    tf(w,"plan","-no-color")
    tf(w,"workspace","new","-no-color","dev")
    tf(w,"workspace","new","-no-color","prod")
    tf(w,"workspace","list","-no-color")
    keys()
    tf(w,"workspace","select","-no-color","dev")
    tf(w,"plan","-no-color")
    tf(w,"workspace","select","-no-color","prod")
    tf(w,"plan","-no-color")
    for e in ["dev","prod"]:
        tf("envs/"+e,"init","-input=false","-no-color","-backend-config=use_path_style=true")
        tf("envs/"+e,"plan","-no-color")
    keys()
finally:
    s.stop()
