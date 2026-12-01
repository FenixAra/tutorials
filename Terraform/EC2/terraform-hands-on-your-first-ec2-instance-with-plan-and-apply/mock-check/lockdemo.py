import os, subprocess, sys, time, boto3
from moto.server import ThreadedMotoServer
s = ThreadedMotoServer(ip_address="127.0.0.1", port=5058, verbose=False); s.start()
ep="http://127.0.0.1:5058"
env = dict(os.environ, AWS_ACCESS_KEY_ID="mock", AWS_SECRET_ACCESS_KEY="mock", AWS_ENDPOINT_URL=ep, NO_COLOR="1")
b3=boto3.client("s3",endpoint_url=ep,region_name="ap-south-1",aws_access_key_id="mock",aws_secret_access_key="mock")
b3.create_bucket(Bucket="tfstate-111122223333-ap-south-1",CreateBucketConfiguration={"LocationConstraint":"ap-south-1"})
d=sys.argv[1]
def tf(*a, **kw): return subprocess.run(["terraform","-chdir="+d,*a],env=env,**kw)
try:
    tf("init","-input=false","-no-color","-backend-config=use_path_style=true")
    for o in b3.list_objects_v2(Bucket="tfstate-111122223333-ap-south-1").get("Contents",[]): print("OBJ",o["Key"])
    p1=subprocess.Popen(["terraform","-chdir="+d,"plan","-no-color","-input=false"],env=env,stdout=open(d+"/p1.log","w"),stderr=subprocess.STDOUT)
    for i in range(40):
        ks=[o["Key"] for o in b3.list_objects_v2(Bucket="tfstate-111122223333-ap-south-1").get("Contents",[])]
        if any(k.endswith(".tflock") for k in ks):
            print("SEEN",ks)
            print(b3.get_object(Bucket="tfstate-111122223333-ap-south-1",Key="hands-on/web.tfstate.tflock")["Body"].read().decode())
            tf("plan","-no-color","-input=false")
            break
        time.sleep(0.05)
    p1.wait()
    print("AFTER",[o["Key"] for o in b3.list_objects_v2(Bucket="tfstate-111122223333-ap-south-1").get("Contents",[])])
finally:
    s.stop()
