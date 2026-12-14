import sys
p, name = sys.argv[1], sys.argv[2]
s = open(p).read()
muts = {
 'anyof_shortcircuit': ("        if self._evaluated_properties is None and self._evaluated_items is None:\n            super().generate_any_of()", "        if True:\n            super().generate_any_of()"),
 'no_branch_sets': ("        elif trial and tracked:", "        elif False:"),
 'ref_untracked': ("        if self._evaluated_properties is None and self._evaluated_items is None:\n            return super().generate_ref()", "        if True:\n            return super().generate_ref()"),
 'not_counts': ("        self._evaluated_properties = self._evaluated_items = None\n        try:\n            super().generate_not()", "        try:\n            super().generate_not()"),
 'no_nested_merge': ("        if unevaluated_properties and self._evaluated_properties is not None:", "        if False:"),
}
a, b = muts[name]
assert a in s, name
open(p, 'w').write(s.replace(a, b, 1))
