How the plan outputs in TF-1..TF-5 were produced (no real AWS, never apply).
python3 -m venv motoenv && motoenv/bin/pip install 'moto[server]'   (moto 5.2.5)
  MOTO_AMIS_PATH=amis.json motoenv/bin/python mockrun.py <tf dir> plan     # TF-1, TF-3, TF-4 plans
  motoenv/bin/python lockdemo.py <copy of storing-.../app>                 # TF-2 lock error (two concurrent plans)
  motoenv/bin/python wsdemo.py <copy of managing-... dir>                  # TF-5 workspaces + envs plans, S3 keys
Moto runs in-process (ThreadedMotoServer); terraform gets fake creds and AWS_ENDPOINT_URL.
The S3 backend needs -backend-config=use_path_style=true against moto.
