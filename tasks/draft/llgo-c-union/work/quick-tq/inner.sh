set -u; cd /app && git config --global --add safe.directory /app
git apply /patches/test.patch || exit 97
git apply /patches/solution.patch || exit 98
ulimit -s unlimited
gofmt -l test/cunion_4f7a; go vet -tags llgo ./test/cunion_4f7a/... 2>&1 | head -5
chmod +x test.sh; ./test.sh --output_path /out/quick.xml new
