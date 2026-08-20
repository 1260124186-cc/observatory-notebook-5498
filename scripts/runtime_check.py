import json, urllib.request
base="http://127.0.0.1:18080"
req=urllib.request.Request(base+"/observations", data=json.dumps({"target":"Vega","observed_at":"2026-08-20T11:00:00Z","site":"ridge-2","description":"steady","tags":["star"]}).encode(), headers={"Content-Type":"application/json"}, method="POST")
with urllib.request.urlopen(req) as r:
    assert r.status == 201
    data=json.load(r)
assert data["target"] == "Vega"
print("runtime ok")
