import parbase, os
for i in range(20):
    assert parbase.Par(16, lambda x: x) == 3200
print("PAR OK", os.environ.get("BE"))
