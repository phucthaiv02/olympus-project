#!/bin/bash
# usage: run.sh <release> File.java...   round-trip: javac -> run -> cfr -> javac -> run -> diff
REL=$1; shift
J=/opt/jdk-25/bin
CFR=/app/cfr/target/cfr-0.153-SNAPSHOT.jar
for f in "$@"; do
  n=$(basename $f .java); w=/tmp/rt/$REL/$n; rm -rf $w; mkdir -p $w/o $w/d $w/r
  $J/javac $( [ $REL = 25 ] || echo --release $REL ) -d $w/o $f 2>$w/javac1.err || { echo "$n: ORIG-COMPILE-FAIL"; continue; }
  timeout 20 $J/java -cp $w/o $n > $w/out1.txt 2>&1
  $J/java -jar $CFR $(find $w/o -name "*.class") --outputdir $w/d --silent true > $w/cfr.log 2>&1
  srcs=$(find $w/d -name '*.java')
  if ! $J/javac $( [ $REL = 25 ] || echo --release $REL ) -nowarn -d $w/r $srcs 2>$w/javac2.err; then echo "$n: RECOMPILE-FAIL ($(grep -c 'error:' $w/javac2.err) errors)"; continue; fi
  timeout 20 $J/java -cp $w/r $n > $w/out2.txt 2>&1
  if diff -q $w/out1.txt $w/out2.txt >/dev/null; then echo "$n: OK"; else echo "$n: OUTPUT-DIFF"; fi
done
