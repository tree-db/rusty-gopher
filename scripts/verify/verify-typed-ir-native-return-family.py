#!/usr/bin/env python3
"""Exact candidate formatter-family replay; prior positive native oracles retained unchanged."""
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile
import time
import zipfile
from types import SimpleNamespace

PRIOR_SHA = "f8fd0f405812988e958f4dc187c557664a1e5a60d9fe5e7499ed0a2704752220"
NEGATIVE_PRIOR_SHA = "c4d7ffcb5cabe619327b2f7a95169a30dcb665b4c78751eb8262e87cd465f86b"
NEGATIVE_PRIOR_PINS = {
  "evidence/custom-returned-panic-error/go.mod": {
    "bytes": 59,
    "sha256": "cd9288b1b61d2db5d1357d031f39e1c68a664bd127e6071a34ef56d4b5ec0ac9"
  },
  "evidence/custom-returned-panic-error/main.go": {
    "bytes": 205,
    "sha256": "47a2755d082c97c0760ababccc1385b0662c5484b9f46ce66a6453e8bdaa822f"
  },
  "evidence/custom-returned-panic-error/native-build.json": {
    "bytes": 276,
    "sha256": "e36f1abba15801b4fadd19a62a826bd65d05aa62b2c338dd61bd4f5ba790d44f"
  },
  "evidence/custom-returned-panic-error/native-build.status": {
    "bytes": 2,
    "sha256": "9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"
  },
  "evidence/custom-returned-panic-error/native-build.stderr": {
    "bytes": 0,
    "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  },
  "evidence/custom-returned-panic-error/native-build.stdout": {
    "bytes": 0,
    "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  },
  "evidence/custom-returned-panic-error/native.json": {
    "bytes": 279,
    "sha256": "84ae1f9b7b7d8304d8bf939fa97aaeab1c6fb6a54a47416406726ea00b586172"
  },
  "evidence/custom-returned-panic-error/native.status": {
    "bytes": 2,
    "sha256": "9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"
  },
  "evidence/custom-returned-panic-error/native.stderr": {
    "bytes": 0,
    "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  },
  "evidence/custom-returned-panic-error/native.stdout": {
    "bytes": 34,
    "sha256": "d1a05ee454995ecadb0e6180e03b07d2680b0efc03277c2ec8c57eeba6ab2b8c"
  },
  "evidence/custom-returned-panic-error/translate.json": {
    "bytes": 279,
    "sha256": "c335b49a0cab4015aea4043ce6bd6affeed157ba20af6dbd65be720e8493c6c3"
  },
  "evidence/custom-returned-panic-error/translate.status": {
    "bytes": 2,
    "sha256": "53c234e5e8472b6ac51c1ae1cab3fe06fad053beb8ebfd8977b010655bfdd3c3"
  },
  "evidence/custom-returned-panic-error/translate.stderr": {
    "bytes": 226,
    "sha256": "23aea0f7b5157a30a73247f965a9a6700356f0a8c54912aa0a0afcac48357a14"
  },
  "evidence/custom-returned-panic-error/translate.stdout": {
    "bytes": 0,
    "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  },
  "evidence/parseuint-mutable-cause/go.mod": {
    "bytes": 55,
    "sha256": "ab476a59dc1d07c7cb81d7e44d9d51a06355dae65845eb39aafb1fcf262cecc5"
  },
  "evidence/parseuint-mutable-cause/main.go": {
    "bytes": 182,
    "sha256": "f53d9216100d3d58afdabb7350abe4b3370d936a45c0eee019035e8414af983c"
  },
  "evidence/parseuint-mutable-cause/native-build.json": {
    "bytes": 274,
    "sha256": "1767e0b52efa9a505166fcdfd436faa9216ef087651485dc3a9c83af3424a73a"
  },
  "evidence/parseuint-mutable-cause/native-build.status": {
    "bytes": 2,
    "sha256": "9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"
  },
  "evidence/parseuint-mutable-cause/native-build.stderr": {
    "bytes": 0,
    "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  },
  "evidence/parseuint-mutable-cause/native-build.stdout": {
    "bytes": 0,
    "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  },
  "evidence/parseuint-mutable-cause/native.json": {
    "bytes": 279,
    "sha256": "9f5b993f9c136a2a9ec03cc655380970fd51c956f8567d33b498c90aed57c08a"
  },
  "evidence/parseuint-mutable-cause/native.status": {
    "bytes": 2,
    "sha256": "9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"
  },
  "evidence/parseuint-mutable-cause/native.stderr": {
    "bytes": 0,
    "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  },
  "evidence/parseuint-mutable-cause/native.stdout": {
    "bytes": 40,
    "sha256": "3a6df6164818dab15799cf79c411e09f19ec99dd4669d0af142d2663c882e842"
  },
  "evidence/parseuint-mutable-cause/translate.json": {
    "bytes": 279,
    "sha256": "d8237791e19f823f8455173304e2fa54677149cf2d459c5b363e9ab77e2533b7"
  },
  "evidence/parseuint-mutable-cause/translate.status": {
    "bytes": 2,
    "sha256": "53c234e5e8472b6ac51c1ae1cab3fe06fad053beb8ebfd8977b010655bfdd3c3"
  },
  "evidence/parseuint-mutable-cause/translate.stderr": {
    "bytes": 177,
    "sha256": "ca12676c9445b70167f8336dc28aed3bc58d2d2d4f92b06a651c2f3d030127ac"
  },
  "evidence/parseuint-mutable-cause/translate.stdout": {
    "bytes": 0,
    "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  },
  "evidence/parseuint-opaque-errors-is/go.mod": {
    "bytes": 58,
    "sha256": "fbfb29f491c142ddd134f0f2cf0e78c7564e0d23b234238c868f6cbd8b0af05c"
  },
  "evidence/parseuint-opaque-errors-is/main.go": {
    "bytes": 164,
    "sha256": "9bb6456b2b3acda4b654b55017735ace82ff4748c2a80b137333f5e26ed4bf7b"
  },
  "evidence/parseuint-opaque-errors-is/native-build.json": {
    "bytes": 276,
    "sha256": "2fc75f018c45b5c8da0e8d60f849ff9fbf78a266b7fb96925ae69f48e2edcef2"
  },
  "evidence/parseuint-opaque-errors-is/native-build.status": {
    "bytes": 2,
    "sha256": "9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"
  },
  "evidence/parseuint-opaque-errors-is/native-build.stderr": {
    "bytes": 0,
    "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  },
  "evidence/parseuint-opaque-errors-is/native-build.stdout": {
    "bytes": 0,
    "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  },
  "evidence/parseuint-opaque-errors-is/native.json": {
    "bytes": 278,
    "sha256": "454b0bbe19092704774bee58b2ad267c0ddc2da603458342998892ddfa189848"
  },
  "evidence/parseuint-opaque-errors-is/native.status": {
    "bytes": 2,
    "sha256": "9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"
  },
  "evidence/parseuint-opaque-errors-is/native.stderr": {
    "bytes": 0,
    "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  },
  "evidence/parseuint-opaque-errors-is/native.stdout": {
    "bytes": 52,
    "sha256": "02ab628644ae990d56af92264afa5de487d6fdf5a3ff588852d93ea4841efaee"
  },
  "evidence/parseuint-opaque-errors-is/translate.json": {
    "bytes": 278,
    "sha256": "39bf2a3e24e7ebeaa8bad5918ccd31d87816884e30289ad9ce47db9f5c9b5a52"
  },
  "evidence/parseuint-opaque-errors-is/translate.stderr": {
    "bytes": 185,
    "sha256": "2ccd50f1d9261b236e22bce7c2658a7c940c6c79414658ef7e92190a4188c77f"
  },
  "evidence/parseuint-opaque-errors-is/translate.status": {
    "bytes": 2,
    "sha256": "53c234e5e8472b6ac51c1ae1cab3fe06fad053beb8ebfd8977b010655bfdd3c3"
  },
  "evidence/parseuint-opaque-errors-is/translate.stdout": {
    "bytes": 0,
    "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  },
  "evidence/parseuint-opaque-json-mutation/native-build.json": {
    "bytes": 276,
    "sha256": "3ae90d4ad3915ab008723266dc74f95d1a3dd2469b0dacca2e538c87b12249ad"
  },
  "evidence/parseuint-opaque-json-mutation/main.go": {
    "bytes": 244,
    "sha256": "8a72dc739f1d6a0eaaa1869a66516b4bd0c35a99b197691996d6a0b0e5118ce4"
  },
  "evidence/parseuint-opaque-json-mutation/go.mod": {
    "bytes": 62,
    "sha256": "1f091d4321c805744f5df8a8d371e70291668d448e43c2a821d46841bd75b436"
  },
  "evidence/parseuint-opaque-json-mutation/native-build.status": {
    "bytes": 2,
    "sha256": "9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"
  },
  "evidence/parseuint-opaque-json-mutation/native-build.stderr": {
    "bytes": 0,
    "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  },
  "evidence/parseuint-opaque-json-mutation/native-build.stdout": {
    "bytes": 0,
    "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  },
  "evidence/parseuint-opaque-json-mutation/native.json": {
    "bytes": 279,
    "sha256": "8a67105ddb4340c67f665b12b33ced55003ba1e22fec756a7f24478c47ff6031"
  },
  "evidence/parseuint-opaque-json-mutation/native.status": {
    "bytes": 2,
    "sha256": "9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"
  },
  "evidence/parseuint-opaque-json-mutation/native.stderr": {
    "bytes": 0,
    "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  },
  "evidence/parseuint-opaque-json-mutation/native.stdout": {
    "bytes": 53,
    "sha256": "467db47d2f2f322cbeb26e4a28b57b721cde9bfb71f5d46e33dc792eb10708da"
  },
  "evidence/parseuint-opaque-json-mutation/translate.json": {
    "bytes": 278,
    "sha256": "b82e6b6dee68571339d3167c20427a31b6a759fbea31292015b737217ddadfa8"
  },
  "evidence/parseuint-opaque-json-mutation/translate.status": {
    "bytes": 2,
    "sha256": "53c234e5e8472b6ac51c1ae1cab3fe06fad053beb8ebfd8977b010655bfdd3c3"
  },
  "evidence/parseuint-opaque-json-mutation/translate.stderr": {
    "bytes": 185,
    "sha256": "aa7bee8797fea72e7e5e5a56217b2cbd6f7eeb88a66e7d4a9076a063bb124406"
  },
  "evidence/parseuint-opaque-json-mutation/translate.stdout": {
    "bytes": 0,
    "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  }
}
PRIOR_PINS = {
  "evidence/parseuint-direct/go.mod": {
    "bytes": 48,
    "sha256": "1f7ba1786a93f2306e6a12c16ac7a52b4299baeace5d92dab6c87949621001e0"
  },
  "evidence/parseuint-direct/main.go": {
    "bytes": 247,
    "sha256": "2e022926f17bf5dee48c448cd3f8cbc6c49036fbc976b049408848bcd452dc1f"
  },
  "evidence/parseuint-direct/native-build.json": {
    "bytes": 276,
    "sha256": "939f3f73596eafed20d9a3a0434afe1f33f892cd737af940191365a3cf697a00"
  },
  "evidence/parseuint-direct/native-build.status": {
    "bytes": 2,
    "sha256": "9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"
  },
  "evidence/parseuint-direct/native-build.stdout": {
    "bytes": 0,
    "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  },
  "evidence/parseuint-direct/native-build.stderr": {
    "bytes": 0,
    "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  },
  "evidence/parseuint-direct/native.json": {
    "bytes": 280,
    "sha256": "321ce1218a767bf8848b803d1f40d1f08d9247805678d6f964ffdc614d7bccae"
  },
  "evidence/parseuint-direct/native.status": {
    "bytes": 2,
    "sha256": "9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"
  },
  "evidence/parseuint-direct/native.stderr": {
    "bytes": 0,
    "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  },
  "evidence/parseuint-direct/native.stdout": {
    "bytes": 115,
    "sha256": "518275fa1e220f37aafdb8a59e488d928a34ef529dbcc46412f746ce42512773"
  },
  "evidence/parseuint-direct/translate.json": {
    "bytes": 277,
    "sha256": "cd546cee75fc9dbedb5c3b48e038fe0c9557572e53bf99bbbb6401c7f4656c2b"
  },
  "evidence/parseuint-direct/translate.status": {
    "bytes": 2,
    "sha256": "53c234e5e8472b6ac51c1ae1cab3fe06fad053beb8ebfd8977b010655bfdd3c3"
  },
  "evidence/parseuint-direct/translate.stderr": {
    "bytes": 160,
    "sha256": "631c17194e83d3f0a89b1d4b484f7fc82963b72995f0248f1cc051998832ab41"
  },
  "evidence/parseuint-direct/translate.stdout": {
    "bytes": 0,
    "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  },
  "evidence/parseuint-forwarded/go.mod": {
    "bytes": 51,
    "sha256": "460a8861746f4e2079a0a47869d0a5f4c3b2506b145229606eea6c15cabce999"
  },
  "evidence/parseuint-forwarded/main.go": {
    "bytes": 268,
    "sha256": "62874a0137196a60dfc17bd5ed36fbe0193e43906f980b98892829e52b8724a3"
  },
  "evidence/parseuint-forwarded/native-build.json": {
    "bytes": 276,
    "sha256": "f9dba3d0ccea284b8dae05abf00342e834198bdd06275cf3112531531a11313a"
  },
  "evidence/parseuint-forwarded/native-build.status": {
    "bytes": 2,
    "sha256": "9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"
  },
  "evidence/parseuint-forwarded/native-build.stderr": {
    "bytes": 0,
    "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  },
  "evidence/parseuint-forwarded/native-build.stdout": {
    "bytes": 0,
    "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  },
  "evidence/parseuint-forwarded/native.json": {
    "bytes": 280,
    "sha256": "bbad76ba1ef7baf971800ed16dfa9afd277fb61338aed42e0265fc9523f39f67"
  },
  "evidence/parseuint-forwarded/native.status": {
    "bytes": 2,
    "sha256": "9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"
  },
  "evidence/parseuint-forwarded/native.stdout": {
    "bytes": 115,
    "sha256": "518275fa1e220f37aafdb8a59e488d928a34ef529dbcc46412f746ce42512773"
  },
  "evidence/parseuint-forwarded/native.stderr": {
    "bytes": 0,
    "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  },
  "evidence/parseuint-forwarded/translate.json": {
    "bytes": 278,
    "sha256": "3ae9f33df0fc2dcab56184f657483b36d857094cb74029fd311a06acb60a3f1f"
  },
  "evidence/parseuint-forwarded/translate.status": {
    "bytes": 2,
    "sha256": "53c234e5e8472b6ac51c1ae1cab3fe06fad053beb8ebfd8977b010655bfdd3c3"
  },
  "evidence/parseuint-forwarded/translate.stderr": {
    "bytes": 142,
    "sha256": "390ed98081367b6bafc7cf64a67abe8ae39f37e5362732f2ae4f10c64a08f778"
  },
  "evidence/parseuint-forwarded/translate.stdout": {
    "bytes": 0,
    "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  }
}
NEGATIVE_CASES = [
  {
    "id": "parseuint-mutable-cause",
    "source": "package main\n\nimport (\n \"fmt\"\n \"strconv\"\n \"errors\"\n)\n\nfunc main() {\n _, err := strconv.ParseUint(\"x\", 10, 8)\n err.(*strconv.NumError).Err = errors.New(\"changed\")\n fmt.Println(err)\n}\n",
    "expected_stdout": "strconv.ParseUint: parsing \"x\": changed\n"
  },
  {
    "id": "custom-returned-panic-error",
    "source": "package main\n\nimport \"fmt\"\n\ntype callbackError struct{}\n\nfunc (callbackError) Error() string {\n panic(\"callback\")\n}\n\nfunc result() error {\n return callbackError{}\n}\n\nfunc main() {\n fmt.Println(result())\n}\n",
    "expected_stdout": "%!v(PANIC=Error method: callback)\n"
  }
]
NEGATIVE_CASES.append({
  "scope": "Independent native-valid opaque dynamic object mutation control. No concrete NumError spelling or reflect/unsafe import; encoding/json can mutate actual dynamic NumError.Num through error interface. Actual native oracle required; translator may legitimately refuse at another earlier boundary.",
  "id": "parseuint-opaque-json-mutation",
  "source": "package main\n\nimport (\n \"encoding/json\"\n \"fmt\"\n \"strconv\"\n)\n\nfunc main() {\n _, err := strconv.ParseUint(\"x\", 10, 8)\n if decodeErr := json.Unmarshal([]byte(`{\"Num\":\"changed\"}`), err); decodeErr != nil {\n  panic(decodeErr)\n }\n fmt.Println(err)\n}\n",
  "expected_stdout": "strconv.ParseUint: parsing \"changed\": invalid syntax\n",
  "expected_stderr": "",
  "expected_exit": 0
})
NEGATIVE_CASES.append({
  "scope": "Native-valid adverse control of currently out-of-scope opaque interface-bearing call, not mutation claim. errors.Is receives actual dynamic ParseUint error, then formatter; no NumError spelling. Actual native and exact translator stage required.",
  "id": "parseuint-opaque-errors-is",
  "source": "package main\n\nimport (\n \"errors\"\n \"fmt\"\n \"strconv\"\n)\n\nfunc main() {\n _, err := strconv.ParseUint(\"x\", 10, 8)\n fmt.Println(errors.Is(err, strconv.ErrSyntax), err)\n}\n",
  "expected_stdout": "true strconv.ParseUint: parsing \"x\": invalid syntax\n",
  "expected_stderr": "",
  "expected_exit": 0
})
NEGATIVE_SHA = {
    "parseuint-opaque-errors-is":"9bb6456b2b3acda4b654b55017735ace82ff4748c2a80b137333f5e26ed4bf7b",
    "parseuint-opaque-json-mutation":"8a72dc739f1d6a0eaaa1869a66516b4bd0c35a99b197691996d6a0b0e5118ce4",
    "parseuint-mutable-cause":"f53d9216100d3d58afdabb7350abe4b3370d936a45c0eee019035e8414af983c",
    "custom-returned-panic-error":"47a2755d082c97c0760ababccc1385b0662c5484b9f46ce66a6453e8bdaa822f",
}
NEGATIVE_STDOUT_SHA = {
    "parseuint-opaque-errors-is":"02ab628644ae990d56af92264afa5de487d6fdf5a3ff588852d93ea4841efaee",
    "parseuint-opaque-json-mutation":"467db47d2f2f322cbeb26e4a28b57b721cde9bfb71f5d46e33dc792eb10708da",
    "parseuint-mutable-cause":"3a6df6164818dab15799cf79c411e09f19ec99dd4669d0af142d2663c882e842",
    "custom-returned-panic-error":"d1a05ee454995ecadb0e6180e03b07d2680b0efc03277c2ec8c57eeba6ab2b8c",
}
NEGATIVE_DIAGNOSTIC = {
    "parseuint-opaque-errors-is":"native returned family requires closed selected interface effects: unproved opaque interface operation",
    "parseuint-mutable-cause":"native NumError returned family requires no concrete NumError/opaque memory exposure in selected source",
    "custom-returned-panic-error":"may need the unimplemented Go fmt recovery boundary",
}

CASES = [
  {
    "id": "parseuint-direct",
    "source": "package main\n\nimport (\n \"fmt\"\n \"strconv\"\n)\n\nfunc main() {\n v, err := strconv.ParseUint(\"x\", 10, 8)\n fmt.Println(v, err)\n v, err = strconv.ParseUint(\"256\", 10, 8)\n fmt.Println(v, err)\n v, err = strconv.ParseUint(\"42\", 10, 8)\n fmt.Println(v, err)\n}\n"
  },
  {
    "id": "parseuint-forwarded",
    "source": "package main\n\nimport (\n \"fmt\"\n \"strconv\"\n)\n\nfunc parse(s string) (uint64, error) {\n return strconv.ParseUint(s, 10, 8)\n}\n\nfunc main() {\n v, err := parse(\"x\")\n fmt.Println(v, err)\n v, err = parse(\"256\")\n fmt.Println(v, err)\n v, err = parse(\"42\")\n fmt.Println(v, err)\n}\n"
  }
]
SOURCE_SHA = {
    "parseuint-direct":"2e022926f17bf5dee48c448cd3f8cbc6c49036fbc976b049408848bcd452dc1f",
    "parseuint-forwarded":"62874a0137196a60dfc17bd5ed36fbe0193e43906f980b98892829e52b8724a3",
}
EXPECTED = b"0 strconv.ParseUint: parsing \"x\": invalid syntax\n255 strconv.ParseUint: parsing \"256\": value out of range\n42 <nil>\n"
EXPECTED_SHA = "518275fa1e220f37aafdb8a59e488d928a34ef529dbcc46412f746ce42512773"

def need(ok, detail):
    if not ok:
        raise RuntimeError(detail)

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def jsonfile(path, value):
    path.write_text(json.dumps(value, sort_keys=True, indent=2)+"\n")

def main():
    need(len(sys.argv)==5, "usage: verifier compiler fresh-evidence retained-prior-zip retained-negative-zip")
    compiler = Path(sys.argv[1]).resolve(strict=True)
    evidence = Path(sys.argv[2])
    need(evidence.is_absolute() and not evidence.exists(), "fresh absolute evidence")
    evidence.mkdir()
    prior_path=Path(sys.argv[3]).resolve(strict=True)
    prior_bytes=prior_path.read_bytes()
    need(len(prior_bytes)==10087 and sha(prior_bytes)==PRIOR_SHA,"different exact retained baseline artifact")
    prior={}
    with zipfile.ZipFile(prior_path) as z:
        names=z.namelist()
        need(len(names)==39 and len(set(names))==len(names),"different exact retained artifact members")
        for path,pin in PRIOR_PINS.items():
            data=z.read(path)
            need(len(data)==pin["bytes"] and sha(data)==pin["sha256"],"different retained native member "+path)
            prior[path]=data
            dest=evidence/"retained-baseline"/path;dest.parent.mkdir(parents=True,exist_ok=True);dest.write_bytes(data)
    negative_path=Path(sys.argv[4]).resolve(strict=True)
    negative_bytes=negative_path.read_bytes()
    need(len(negative_bytes)==171537 and sha(negative_bytes)==NEGATIVE_PRIOR_SHA,"different exact retained negative artifact")
    negative_prior={}
    with zipfile.ZipFile(negative_path) as z:
        names=z.namelist()
        need(len(names)==187 and len(set(names))==len(names),"different exact retained negative artifact members")
        for path,pin in NEGATIVE_PRIOR_PINS.items():
            data=z.read(path)
            need(len(data)==pin["bytes"] and sha(data)==pin["sha256"],"different retained negative native member "+path)
            negative_prior[path]=data
            dest=evidence/"retained-adverse"/path;dest.parent.mkdir(parents=True,exist_ok=True);dest.write_bytes(data)
    need(sha(EXPECTED)==EXPECTED_SHA, "different independent frozen native expectation")
    env={k:v for k,v in os.environ.items() if not k.startswith(("GO","CGO","RUST","CARGO"))}
    env.update(GOENV="off",GOWORK="off",GOTOOLCHAIN="local",GOFLAGS="",GOOS="linux",GOARCH="amd64",
               GOAMD64="v1",CGO_ENABLED="0",GOPROXY="off",GOSUMDB="off",GOEXPERIMENT="",GODEBUG="",
               GOFIPS140="off",GOCACHEPROG="",GOMAXPROCS="2",GOTELEMETRY="off",LC_ALL="C")
    go=Path(shutil.which("go",path=env["PATH"])).resolve(strict=True)
    rustup=Path(shutil.which("rustup",path=env["PATH"])).resolve(strict=True)
    state={"schema":"rg-native-return-family-candidate/v1","retained_native":{"run":51782295309,"artifact":17847247025,"sha256":PRIOR_SHA},"retained_adverse_native":{"run":51784864177,"artifact":17848129084,"sha256":NEGATIVE_PRIOR_SHA},"compiler_sha256":sha(compiler.read_bytes()),"cases":{}}
    jsonfile(evidence/"result.json",state)
    def run(folder,label,args,cwd,e,timeout=180):
        start=time.monotonic()
        p=subprocess.run(args,cwd=cwd,env=e,capture_output=True,timeout=timeout)
        (folder/(label+".stdout")).write_bytes(p.stdout)
        (folder/(label+".stderr")).write_bytes(p.stderr)
        (folder/(label+".status")).write_text(f"{p.returncode}\n")
        receipt={"status":p.returncode,"stdout_sha256":sha(p.stdout),"stderr_sha256":sha(p.stderr),
                 "stdout_bytes":len(p.stdout),"stderr_bytes":len(p.stderr),"elapsed_seconds":time.monotonic()-start}
        jsonfile(folder/(label+".json"),receipt)
        return p,receipt
    with tempfile.TemporaryDirectory(prefix="rg-native-return-family-") as tmp:
        root=Path(tmp).resolve(strict=True)
        empty,tools,home=root/"empty",root/"rust-tools",root/"cargo-home"
        for p in (empty,tools,home):
            p.mkdir()
        gv,_=run(evidence,"go-version",[go,"version"],root,env)
        need(gv.returncode==0 and gv.stdout==b"go version go1.26.3 linux/amd64\n","different actual Go toolchain")
        rustbin=Path(subprocess.check_output([rustup,"which","--toolchain","1.93.1","rustc"],env=env).decode().strip()).parent
        for name in ("cargo","rustc","rustdoc","cc","gcc","as","ar","ld","strip","ranlib"):
            src=rustbin/name if name in {"cargo","rustc","rustdoc"} else Path(shutil.which(name,path="/usr/bin:/bin") or "")
            need(src.is_file() and src.is_absolute(),f"missing actual linker/tool {name}")
            (tools/name).symlink_to(src.resolve())
        need(shutil.which("go",path=str(tools)) is None,"Rust build PATH leaked Go")
        rust_env={"PATH":str(tools),"HOME":str(empty),"CARGO_HOME":str(home),"CARGO_NET_OFFLINE":"true",
                  "CARGO_INCREMENTAL":"0","CARGO_BUILD_JOBS":"1","LC_ALL":"C"}
        bare={"PATH":"","HOME":str(empty),"LC_ALL":"C"}
        rv,_=run(evidence,"rust-version",[tools/"rustc","-vV"],root,rust_env)
        need(rv.returncode==0 and b"release: 1.93.1\n" in rv.stdout and b"host: x86_64-unknown-linux-gnu\n" in rv.stdout,
             "different actual Rust toolchain")
        for case in CASES+NEGATIVE_CASES:
            name=case["id"]; source=case["source"].encode()
            state["cases"][name]={"source_sha256":sha(source),"status":"started"}
            try:
                negative=name in NEGATIVE_SHA
                need(sha(source)==(NEGATIVE_SHA if negative else SOURCE_SHA)[name],"different frozen neutral original")
                case_root,folder=root/name,evidence/name
                case_root.mkdir();folder.mkdir()
                app=case_root/"source";app.mkdir()
                mod=f"module example.test/{name}\n\ngo 1.26.3\n".encode()
                (app/"main.go").write_bytes(source);(app/"go.mod").write_bytes(mod)
                (folder/"main.go").write_bytes(source);(folder/"go.mod").write_bytes(mod)
                exe=case_root/"native"
                if negative:
                    expected=case["expected_stdout"].encode()
                    need(sha(expected)==NEGATIVE_STDOUT_SHA[name],"different independent negative expectation")
                    retained=negative_prior
                else:
                    expected=EXPECTED
                    retained=prior
                prefix="evidence/"+name+"/"
                need(retained[prefix+"main.go"]==source and retained[prefix+"go.mod"]==mod and
                     retained[prefix+"native-build.status"]==b"0\n" and retained[prefix+"native.status"]==b"0\n" and
                     retained[prefix+"native.stdout"]==expected and retained[prefix+"native.stderr"]==b"" and
                     retained[prefix+"native-build.stdout"]==retained[prefix+"native-build.stderr"]==b"",
                     "different exact retained native oracle "+name)
                brec=json.loads(retained[prefix+"native-build.json"]);nrec=json.loads(retained[prefix+"native.json"])
                native=SimpleNamespace(returncode=0,stdout=retained[prefix+"native.stdout"],stderr=retained[prefix+"native.stderr"])
                need(not exe.exists(),"retained native unexpectedly reexecuted")
                crate=case_root/"generated"
                tr,trec=run(folder,"translate",[compiler,"translate","--backend","typed-ir","--source",app,"--package",".",
                    "--tests","omit","--postprocess","none","--out",crate],case_root,env)
                need((app/"main.go").read_bytes()==source and (app/"go.mod").read_bytes()==mod,"original changed")
                outcome={"source_sha256":sha(source),"native_build":brec,"native":nrec,"translation":trec,"native_reused":True}
                state["cases"][name]=outcome
                if tr.returncode:
                    need(tr.returncode==2 and not tr.stdout and not crate.exists() and not crate.is_symlink(),
                         "non-atomic or wrong actual translator failure")
                    refusal=json.loads(tr.stderr)
                    need(refusal.get("code") and refusal.get("detail"),"no actual translator diagnostic")
                    outcome.update(status="structured-refusal",diagnostic=refusal)
                    print(name,"MEASURED_TRANSLATION_REFUSAL",json.dumps(refusal,sort_keys=True))
                    jsonfile(evidence/"result.json",state)
                    need(negative,"unexpected current compiler refusal "+name)
                    if name in NEGATIVE_DIAGNOSTIC:
                        need(NEGATIVE_DIAGNOSTIC[name] in refusal["detail"],"unexpected actual negative refusal "+name)
                    else:
                        # The opaque JSON operation may be rejected by an
                        # earlier unsupported native provider. No claim it
                        # actually reached the new closed-effect guard.
                        outcome["opaque_scope_guard_reached"]="closed selected interface effects" in refusal["detail"]
                        jsonfile(evidence/"result.json",state)
                    continue
                need(not negative,"unsafe/unproved formatter control unexpectedly admitted "+name)
                need(not tr.stderr and crate.is_dir(),"unexpected translator output")
                manifest=json.loads((crate/"go2rust-manifest.json").read_bytes())
                need(len(manifest["files"])==1 and manifest["files"][0]["go"]=="main.go" and
                     manifest["files"][0]["sha256"]==sha(source) and manifest["files"][0]["rust"]=="src/go/main.rs",
                     "different actual source counterpart")
                need((crate/"Cargo.toml").read_text()=='[package]\nname = "go2rust-output"\nversion = "0.0.0"\nedition = "2021"\npublish = false\n' and
                     (crate/"Cargo.lock").read_text()=='# Generated by go2rust.\nversion = 4\n\n[[package]]\nname = "go2rust-output"\nversion = "0.0.0"\n',
                     "unexpected Rust project build authority")
                for parent in [crate,*crate.parents]:
                    need(not (parent/".cargo").exists(),"unexpected Cargo parent config")
                for notice,digest in {"LICENSE-Go":"911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad",
                                      "PATENTS-Go":"96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc"}.items():
                    path=crate/notice
                    need(path.is_file() and not path.is_symlink() and sha(path.read_bytes())==digest,
                         "different actual canonical Go notice")
                leafs=[]; retained=folder/"crate";retained.mkdir()
                for p in sorted(crate.rglob("*")):
                    rel=p.relative_to(crate).as_posix()
                    need(not p.is_symlink() and p.resolve(strict=True)==p,"unexpected generated symlink")
                    if p.is_dir():
                        need(rel=="src" or rel.startswith("src/"),"unexpected crate dir")
                        continue
                    if rel.startswith("src/"):
                        need(rel.endswith(".rs"),"unexpected generated source")
                        leafs.append(rel)
                    else:
                        need("/" not in rel and (rel in {"Cargo.toml","Cargo.lock","LICENSE-Go","PATENTS-Go","rustfmt.toml"} or
                             rel.startswith("go2rust-") and rel.endswith(".json")),"unexpected generated build input")
                    need(p.is_file(),"unexpected generated nonregular file")
                    body=p.read_bytes()
                    if rel=="rustfmt.toml":
                        need(body==b'edition = "2021"\nstyle_edition = "2021"\n',"different canonical rustfmt configuration")
                    dest=retained/rel;dest.parent.mkdir(parents=True,exist_ok=True);dest.write_bytes(body)
                need("src/main.rs" in leafs and "src/go/main.rs" in leafs,"missing actual Rust source")
                need(not exe.exists(),"retained native executable unexpectedly exists")
                app.rename(case_root/"detached-source")
                outcome["profiles"]={}
                for profile in ("debug","release"):
                    target=case_root/("target-"+profile)
                    args=[tools/"cargo","build","--offline","--locked","--target-dir",target,"--message-format=json"]
                    if profile=="release":args.append("--release")
                    built,br=run(folder,profile+"-cargo",args,crate,rust_env)
                    pp={"build":br}
                    outcome["profiles"][profile]=pp
                    if built.returncode:
                        outcome["status"]="rust-build-failed";jsonfile(evidence/"result.json",state)
                        raise RuntimeError("actual Rust build failure "+name+" "+profile)
                    msgs=[json.loads(line) for line in built.stdout.splitlines()]
                    need([m["success"] for m in msgs if m.get("reason")=="build-finished"]==[True],"actual build-finished absent")
                    record,=[m for m in msgs if m.get("reason")=="compiler-artifact" and m.get("executable")]
                    rex=target/profile/"go2rust-output"
                    need(record["target"]["kind"]==["bin"] and record["fresh"] is False and
                         Path(record["manifest_path"])==crate/"Cargo.toml" and Path(record["executable"])==rex,
                         "different actual Rust executable receipt")
                    linked,=[p for p in rex.parent.joinpath("deps").iterdir() if re.fullmatch(r"go2rust_output-[0-9a-f]+",p.name)
                             and p.is_file() and not p.is_symlink() and p.samefile(rex)]
                    dep=linked.with_suffix(".d").read_bytes();(folder/(profile+".rustc-dep-info")).write_bytes(dep)
                    prefix=str(linked).replace("\\","\\\\").replace(" ","\\ ")+": "
                    rule,=[line[len(prefix):] for line in dep.decode().splitlines() if line.startswith(prefix)]
                    deps=[(crate/re.sub(r"\\(.)",r"\1",p)).resolve(strict=True).relative_to(crate).as_posix()
                          for p in re.findall(r"(?:\\[^\r\n]|[^\\\s])+",rule)]
                    need(sorted(deps)==sorted(leafs),"different exact linked Rust leaf inventory")
                    execution,xr=run(folder,profile,[rex],empty,bare,30)
                    pp["execution"]=xr
                    need(execution.returncode==native.returncode and execution.stdout==native.stdout and execution.stderr==native.stderr,
                         "actual Rust differs from frozen native")
                if "status" not in outcome:
                    outcome["status"]="native-rust-parity"
                jsonfile(evidence/"result.json",state)
            except Exception as err:
                failed=state["cases"][name]
                failed["observed_status"]=failed.get("status","started")
                failed["status"]="qualification-failed"
                failed["qualification_error"]=str(err)
                print(name,"QUALIFICATION_FAILED",str(err))
                jsonfile(evidence/"result.json",state)
    print(json.dumps({k:v["status"] for k,v in state["cases"].items()},sort_keys=True))
    expected={case["id"]:"native-rust-parity" for case in CASES}
    expected.update({case["id"]:"structured-refusal" for case in NEGATIVE_CASES})
    need({name:value["status"] for name,value in state["cases"].items()}==expected,
         "one or more independent current qualification cases failed; see retained per-case results")

if __name__=="__main__":
    main()
