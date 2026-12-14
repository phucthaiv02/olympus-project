# Fix-its from the analyzers are lost or mangled in CodeChecker reports

## What I am trying to do

I analyze C++ code with the Clang Static Analyzer and clang-tidy through CodeChecker and want to see, and apply, the
fixes the analyzers suggest without installing `clang-apply-replacements` on every machine.

## What happens (pinned f3765d4)

1. Clang SA writes fix-its into its plist (for example `optin.cplusplus.VirtualCall` with
   `-analyzer-config optin.cplusplus.VirtualCall:ShowFixIts=true`, see clang `test/Analysis/virtualcall-fixits.cpp`):

   ```
   <key>fixits</key>
   <array>
    <dict>
     <key>remove_range</key>
     <array>
      <dict><key>line</key><integer>3</integer><key>col</key><integer>9</integer><key>file</key><integer>0</integer></dict>
      <dict><key>line</key><integer>3</integer><key>col</key><integer>8</integer><key>file</key><integer>0</integer></dict>
     </array>
     <key>insert_string</key><string>S::</string>
    </dict>
   </array>
   ```

   The end location is inclusive (last removed character); end col = start col - 1 is a pure insertion.
   The fix-its can be on the diagnostic or inside an `event` piece of the path.

2. `report_converter/report/parser/plist.py` ignores `fixits`, and `clangsa/result_handler.py` rewrites every plist
   after analysis through the Report model, so the fix-its are gone from the result directory.
3. `CodeChecker parse` (plaintext and `-e json`) cannot show them.
4. clang-tidy YAML replacements (`clang_tidy_yaml/parser.py`) become fake notes `"S:: (fixit)"` that carry only the start
   position, not the replaced range.
5. `CodeChecker fixit DIR --apply` only knows `DIR/fixit/*.yaml` and exits with
   "clang-apply-replacements tool is not found" when the tool is missing (TODO in `cli/fixit.py`:
   "Currently clang-tidy is the only tool which supports the dumping of fixit replacements").

Related: #4064 (maintainer: a FixIt should be its own kind, not a note), #799, #4063.

## What I expect

- Fix-its are first-class in reports: file, range, replacement; plist read/write round-trips them in Clang's format,
  on diagnostics and on events, including the rewrite after analysis.
- clang-tidy YAML replacements become fix-its (Offset/Length give the range), not notes.
- `CodeChecker parse` prints `Fix-it: <path>:<l1>:<c1>-<l2>:<c2> "<replacement>"` under each report and the JSON
  output has a `fixits` list (`file`, `range`, `replacement`), end exclusive.
- `CodeChecker fixit DIR --apply` applies plist fix-its in Python: identical fix-its once, overlapping or same-start
  fix-its skipped, files modified after the plist untouched.

Out of scope: the web server / store, clang-tidy stdout parsing, interactive mode for plist fix-its.
