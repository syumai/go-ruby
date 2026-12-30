"""Build the pinned upstream fixture on the trusted build machine."""
import hashlib
import itertools
import json
import os
import shutil
import subprocess
import sys


def build(root, config, log, timeout):
    fixture = root / "spec/ffi/fixtures"
    args = ["CPU=wasm32", "OS=wasi"]
    env = os.environ.copy()
    if sys.platform == "darwin":
        # The gruby SDK's Darwin partial link consumes LLVM bitcode.
        env["CC"] = env.get("CC", "cc") + " -flto"
    subprocess.run(["make", *args], cwd=fixture, env=env, stdout=log,
                   stderr=subprocess.STDOUT, check=True, timeout=timeout)
    objects = root.parent / "objects"
    objects.mkdir()
    for obj in fixture.glob("*.o"):
        obj.rename(objects / obj.name)
    files = [*fixture.glob("*.c"), *fixture.glob("*.h"),
             fixture / "GNUmakefile", fixture / "libtest.so"]
    manifest = {"args": args, "files": {
        f.name: hashlib.sha256(f.read_bytes()).hexdigest() for f in files}}
    (root / "ffi-build.json").write_text(json.dumps(manifest))
    shutil.copyfile(config / "ffi/verify_build.rb", root / "verify_build.rb")
    functions = {
        "bool_return_true": [[], "bool"], "bool_return_false": [[], "bool"],
        "bool_return_val": [["bool"], "bool"], "bool_reverse_val": [["bool"], "bool"],
    }
    types = dict(s8="char", u8="uchar", s16="short", u16="ushort", s32="int",
                 u32="uint", s64="long_long", u64="ulong_long", sL="long",
                 uL="ulong", f32="float", f64="double")
    for suffix, kind in types.items():
        symbol = kind if suffix in ("sL", "uL", "f32", "f64") else suffix
        functions["ret_" + symbol] = [[kind], kind]
        functions["set_" + symbol] = [[kind], "void"]
        functions["get_" + symbol] = [[], kind]
    for triple in itertools.product(types, repeat=3):
        signature = [types[t] for t in triple] + ["buffer_out"]
        functions["pack_" + "".join(triple) + "_s64"] = [signature, "void", 24]
    for name in ("setErrno", "setLastError"):
        functions[name] = [["int"], "void"]
    for kind in ("enum", "bitmask"):
        for prefix in ("untagged", "untagged_typedef"):
            functions[f"test_{prefix}_{kind}"] = [["int"], "int"]
        functions[f"test_untagged_nonint_{kind}"] = [["uchar"], "uchar"]
        for i, t in enumerate(("ushort", "uint", "ulong_long"), 1):
            functions[f"test_tagged_nonint_{kind}{i}"] = [[t], t]
        for i in range(1, 5):
            functions[f"test_tagged_typedef_{kind}{i}"] = [["int"], "int"]
    for i, t in enumerate(("char", "short", "int", "long_long"), 1):
        functions[f"test_tagged_nonint_signed_bitmask{i}"] = [[t], t]
    functions["test_tagged_uint_bitmask"] = [["uint"], "uint"]
    bindings = objects / "bindings.json"
    bindings.write_text(json.dumps({
        "objects": [str(objects / f) for f in (
            "BoolTest.o", "NumberTest.o", "EnumTest.o", "BitmaskTest.o", "LastErrorTest.o")],
        "license": str(fixture.parent / "LICENSE.SPECS"),
        "library": "/spec/ffi/fixtures/libtest.so", "functions": functions}))
    return str(bindings)
