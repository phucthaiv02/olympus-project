cd /c/Users/phuct/Desktop/olympus-project/pkl-recursive-typealias
bash work/run_in_image.sh olympus-task-pkl-recursive-typealias:01466721d6ff 'chmod +x test.sh; ./test.sh --output_path /tmp/new.xml new > /tmp/new.log 2>&1; echo rc=$?; grep -E "error:|warning: \[NullAway|^e: |FAILED|BUILD" /tmp/new.log | head -60; grep -o "<testsuite [^>]*>" /tmp/new.xml'
MSYS_NO_PATHCONV=1 docker cp pkl-rta-dev:/tmp/new.log work/dev_new.full.log
MSYS_NO_PATHCONV=1 docker cp pkl-rta-dev:/tmp/new.xml work/dev_new.xml
docker rm -f pkl-rta-dev >/dev/null
