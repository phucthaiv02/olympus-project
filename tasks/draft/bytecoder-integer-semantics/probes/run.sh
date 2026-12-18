#!/bin/bash
# Usage (inside the task image, probes mounted at /probes): bash /probes/run.sh [Name ...]
# For each probe src/<Name>.java: javac, run on the JVM, compile to JS and to Wasm with the Bytecoder CLI
# built in /app, run both with node, and diff against the JVM output.
# Outputs: /probes/out/<Name>.jvm, .js, .wasm and .js.diff / .wasm.diff
set -u
P=/probes; CLI=$(ls /app/cli/target/bytecoder-cli-*-executable.jar | head -1)
W=/tmp/pw; mkdir -p $W/classes $P/out
names=("$@"); [ ${#names[@]} -eq 0 ] && names=($(cd $P/src && ls *.java | sed 's/\.java$//'))
for n in "${names[@]}"; do
  javac -nowarn -d $W/classes $P/src/$n.java || { echo "$n: javac failed"; continue; }
  java -cp $W/classes $n > $P/out/$n.jvm 2>&1
  rm -rf $W/js/$n $W/wasm/$n; mkdir -p $W/js/$n $W/wasm/$n
  t0=$(date +%s%N)
  java -jar $CLI compile js -classpath=$W/classes -mainclass=$n -builddirectory=$W/js/$n > $W/js/$n.log 2>&1 || echo "$n: js compile failed: $(grep -m1 -i 'exception\|error' $W/js/$n.log)"
  t1=$(date +%s%N)
  (cd $W/js/$n && timeout 60 node -e '
     const fs = require("fs");
     eval(fs.readFileSync("bytecoderclasses.js","utf8") + "\n;globalThis.bytecoder = bytecoder;");
     try { bytecoder.exports.main(); } catch (e) {
       let m = e && e.message; if (m && typeof m === "object") { try { m = bytecoder.toJSString(m); } catch (x) {} }
       console.log("UNCAUGHT " + (e && e.constructor ? e.constructor.name : "") + " " + m); }
  ') > $P/out/$n.js 2>&1
  t2=$(date +%s%N)
  java -jar $CLI compile wasm -classpath=$W/classes -mainclass=$n -builddirectory=$W/wasm/$n > $W/wasm/$n.log 2>&1 || echo "$n: wasm compile failed: $(grep -m1 -i 'exception\|error' $W/wasm/$n.log)"
  (cd $W/wasm/$n && timeout 60 node -e '
     const fs = require("fs");
     eval(fs.readFileSync("bytecoderruntime.js","utf8") + "\n;globalThis.bytecoder = bytecoder;");
     const wasmFile = fs.readdirSync(".").find(f => f.endsWith(".wasm"));
     WebAssembly.instantiate(fs.readFileSync(wasmFile), bytecoder.imports).then(r => {
       bytecoder.init(r.module, r.instance); bytecoder.bootstrap(); bytecoder.initializeFileIO();
       try { bytecoder.instance.exports.main(null, bytecoder.instance.exports.newObjectArray(null, 0)); }
       catch (e) { console.log("UNCAUGHT " + e); }
     }, e => console.log("INSTANTIATE FAILED " + e));
  ') > $P/out/$n.wasm 2>&1
  echo "== $n  (js compile $(( (t1-t0)/1000000 )) ms, node $(( (t2-t1)/1000000 )) ms)"
  diff $P/out/$n.jvm $P/out/$n.js > $P/out/$n.js.diff && echo "  JS:   same as JVM" || { echo "  JS:   DIFFERS"; head -60 $P/out/$n.js.diff; }
  diff $P/out/$n.jvm $P/out/$n.wasm > $P/out/$n.wasm.diff && echo "  Wasm: same as JVM" || { echo "  Wasm: DIFFERS"; head -40 $P/out/$n.wasm.diff; }
done
