# invoked with shared paths by replay.sh; generate an unchanged multi-package Go producer + consumer
mkdir -p "$w/prod/choose"; cp "$u/ternary.go" "$w/prod/choose/"
printf 'module example.org/mapping\ngo 1.26\n' > "$w/prod/go.mod"; cp "$d/oracle/producer.in" "$w/prod/producer.go";cp "$d/oracle/producer_test.in" "$w/prod/producer_test.go"
(cd "$w/prod";go test -count=1 -buildvcs=false .) > "$w/prod-go.out"
"$c" translate --source "$w/prod" --package . --tests unit-examples --postprocess none --out "$w/prod-gen"
for m in debug release;do flags=();[[ $m = debug ]]||flags=(--release);cargo_clean test --manifest-path "$w/prod-gen/Cargo.toml" --offline --quiet "${flags[@]}" > "$w/prod-$m.log";grep -F '1 passed' "$w/prod-$m.log"; done
# Structural holdouts: a different callback, dropped/duplicated/mutated input
# or invocation before evaluating the conditional must not enter the open ABI.
for k in before twice changed;do
 mkdir "$w/neg-$k";cp "$u/go.mod" "$w/neg-$k/go.mod"
 case "$k" in
 before) body='tmp:=f(a);if c{return tmp};return f(b)' ;;
 twice) body='if c{_=f(a);return f(a)};return f(b)' ;;
 changed) body='if !c{return f(a)};return f(b)' ;;
 esac
 printf 'package choose\nfunc X[A,B any](c bool,a,b A,f func(A)B)B{%s}\n' "$body" > "$w/neg-$k/x.go"
 if "$c" translate --source "$w/neg-$k" --package . --tests omit --out "$w/neg-out-$k" > "$w/neg-$k.log" 2>&1;then echo "unsupported $k accepted";exit 1;fi
 grep -F '"code":"unsupported"' "$w/neg-$k.log";test ! -e "$w/neg-out-$k"
done
# Mutable function variables (including nil) must not be translated as function items.
printf 'package oracle\nimport t "example.org/mapping/choose"\nfunc Bad(b bool, f func(int) bool) bool{return t.IfFunc(b,1,2,f)}\n' >"$w/prod/bad.go"
if "$c" translate --source "$w/prod" --package . --tests omit --out "$w/nil-out" >"$w/nil.log" 2>&1;then echo 'mutable generic selector callback wrongly accepted';exit 1;fi
grep -F '"code":"unsupported"' "$w/nil.log";test ! -e "$w/nil-out"
# The stricter source-caller policy refuses an actual eager call even when its
# value could be thrown away by the branch. Do not accidentally erase effects.
printf 'package oracle\nimport t "example.org/mapping/choose"\nfunc compute()int{return 0}\nfunc Bad(b bool) bool{return t.IfFunc(b,compute(),2,odd)}\n' >"$w/prod/bad.go"
if "$c" translate --source "$w/prod" --package . --tests omit --out "$w/eager-out" >"$w/eager.log" 2>&1;then echo 'nontrivial eager operand accepted';exit 1;fi
grep -F 'nontrivial eager operands' "$w/eager.log";test ! -e "$w/eager-out"
# A swapped branch must change externally visible results even though the
# callback is still called once. Mutate only a disposable generated crate.
cp -R "$w/port" "$w/mutant";cp -R "$w/rust" "$w/mutant-rust";sed -i 's|path="../port"|path="../mutant"|' "$w/mutant-rust/Cargo.toml"
sed -i 's/x3(if x0 { x1 } else { x2 })/x3(if x0 { x2 } else { x1 })/' "$w/mutant/src/ported/ternary.rs"
cargo_clean run --manifest-path "$w/mutant-rust/Cargo.toml" --offline --quiet >"$w/mutant.out"
if cmp -s "$w/go.out" "$w/mutant.out";then echo 'oracle missed wrong selected mapper input';exit 1;fi
echo 'Mutating just the mapped branch breaks native Go parity as expected.'
