"""Build the pinned upstream fixture on the trusted build machine."""
import hashlib
import itertools
import json
import os
import platform
import shutil
import subprocess
import sys


def build_extension(root, config, objects, log, timeout):
    # Compile the original companion extension with its own extconf and
    # Makefile. Link the same object into ffi_c in both native modes.
    directory = root / "spec/ffi/embed-test/ext"
    inputs = {p: hashlib.sha256((directory / p).read_bytes()).hexdigest()
              for p in ("embed.c", "extconf.rb")}
    headers = config.parents[1] / "ext/sdk/include"
    state = "gruby_entry_" + hashlib.sha256(b"ffi/ffi_c").hexdigest() + "_state"
    flags = "-fPIC -O2" + (" -flto" if sys.platform == "darwin" else "")
    make = ["make", f"CFLAGS={flags}", f"CPPFLAGS=-DGRUBY_MODULE={state}",
            f'INCFLAGS=-I"{headers}" -include gruby/ffi_extension.h']
    for cmd in ([os.getenv("GRUBY_RUBY") or "ruby", "extconf.rb"], make):
        subprocess.run(cmd, cwd=directory, stdout=log, stderr=subprocess.STDOUT,
                       check=True, timeout=timeout)
    (directory / "embed.o").rename(objects / "embed.o")
    target = directory / "embed_test.so"
    if sys.platform == "darwin":
        (directory / "embed_test.bundle").rename(target)
    files = {f.name: hashlib.sha256(f.read_bytes()).hexdigest()
             for f in directory.iterdir() if f.suffix in (".rb", ".c", ".h", ".so") or f.name == "Makefile"}
    if any(files[name] != sha for name, sha in inputs.items()):
        raise ValueError("modified FFI companion source")
    log.write(f"Verified FFI companion embed.c {files['embed.c']} embed_test.so {files[target.name]}\n".encode())
    (directory / ".gruby-make.json").write_text(json.dumps({"target": "embed_test", "files": files}))
    (root / "prebuilt").mkdir()
    shutil.copyfile(config / "ffi/mkmf.rb", root / "prebuilt/mkmf.rb")
    return {"library": "/" + target.relative_to(root).as_posix(), "sha256": files[target.name],
            "init": "Init_embed_test", "module": "EmbedTest", "method": "testfunc", "register": "do_work"}


def fixture_args(gruby, timeout):
    target = subprocess.check_output([gruby, "-e", "print RUBY_PLATFORM"],
                                     text=True, timeout=timeout).strip()
    if target not in ("wasm32-wasi", "wasm64-wasi"):
        raise ValueError(f"unexpected FFI guest platform: {target!r}")
    cpu, os_name = target.split("-")
    return [f"CPU={cpu}", f"OS={os_name}"]


def build(root, config, log, timeout, gruby):
    fixture = root / "spec/ffi/fixtures"
    args = fixture_args(gruby, timeout)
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
    # The native ABI passes mixed float/double unions in integer registers
    # on AArch64 and SSE registers on x86-64. Four doubles form an HFA.
    records = {
        "union_test_t": ["ulong_long", 2], "union_small_test_t": ["ushort", 1],
        "union_mixed_test_t": ["uint", 1],
        "union_float_test_t": ["double" if platform.machine() == "x86_64" else "ulong_long", 1],
        "union_double_t": ["double", 4],
    }
    types["long"] = "long"
    for record, members in {
        "union_test_t": "s8 s16 s32 s64 long f32 f64", "union_small_test_t": "s8 s16",
        "union_mixed_test_t": "s8 f32", "union_float_test_t": "f32 f64",
    }.items():
        functions[record.removesuffix("_test_t") + "_size"] = [[], "uint"]
        for suffix in members.split():
            scalar = types[suffix]
            for mode, kind in (("ptr", "ref:" + record), ("val", record)):
                functions[f"{record}_{mode}_align_{suffix}"] = [[kind], scalar]
                functions[f"{record}_{mode}_make_union_with_{suffix}"] = [[scalar], kind]
    for suffix in "s8 s16 s32 s64 long f32 f64".split():
        record = "align_" + suffix
        records[record] = {"fields": ["char", types[suffix]]}
        functions["struct_align_" + suffix] = [["ref:" + record], types[suffix]]
    records["octet"] = ["uchar", 1]
    records["array_record"] = {"fields": ["char"] + ["int"] * 5}
    functions.update({
        "struct_field_s8": [["ref:octet"], "char"],
        "struct_align_nested_struct": [["ref:align_s32"], "int"],
        "struct_make_container_struct": [["int"], "ref:align_s32"],
        "struct_return_s8s32": [[], "align_s32"],
        "struct_s8s32_set": [["char", "int"], "align_s32"],
        "struct_s8s32_get_s8": [["align_s32"], "int_as_char"],
        "struct_s8s32_get_s32": [["align_s32"], "int"],
        "struct_s8s32_s32_ret_s32": [["align_s32", "int"], "int"],
        "struct_s8s32_s64_ret_s64": [["align_s32", "long_long"], "long_long"],
        "struct_s8s32_ret_s8s32": [["align_s32"], "align_s32"],
        "struct_s32_ptr_s32_s8s32_ret_s32": [
            ["int", "out:align_s32", "int", "align_s32"], "int"],
        "struct_make_struct_with_array": [["int"] * 5, "ref:array_record"],
        "struct_field_array": [["ref:array_record"], "interior"],
        "bugged_struct_size": [[], "uint"],
    })
    vector = "union_double_t"
    functions["union_double_coord"] = [["double"] * 4, vector]
    functions["union_double_add"] = [[vector, vector], vector]
    for field in "xyzt":
        functions["union_double_get_" + field] = [[vector], "double"]
    functions["ptr_from_address"] = [["ulong_long"], "echo"]
    functions["buffer_equals"] = [["bytes", "cstring", "length"], "int"]
    functions["string_dummy"] = [["cstring"], "void"]
    functions["string_null"] = [[], "cstring"]
    functions["testAdd"] = [["int", "int"], "int"]
    functions["testFunctionAdd"] = [["int", "int", "add_cb"], "int"]
    functions["struct_call_add_cb"] = [["first_cb", "int", "int"], "int"]
    functions["struct_call_sub_cb"] = [["second_cb", "int", "int"], "int"]
    functions["testClosureVrDva"] = [["double", "cb_d"], "double"]
    functions["testClosureVrILva"] = [["int", "long", "cb_i", "cb_l"], "long"]
    functions["testClosureVrV"] = [["void_cb"], "void"]
    functions["testClosureVrLD"] = [["ld_result"], "longdouble"]
    functions["testClosureLDrV"] = [["ld_arg", "longdouble"], "void"]
    callbacks = {"unary": [["int"], "int"], "lookup": [[], "unary"],
                 "apply": [["unary", "int"], "int"]}
    functions["testReturnsClosure"] = [["lookup", "int"], "int"]
    functions["testArgumentClosure"] = [["apply", "unary", "int"], "int"]
    nullable = ["testOptionalClosureBrV"]
    for tag, kind in {"B": "char", "S": "short", "I": "int", "F": "float", "D": "double",
                      "L": "long", "LL": "long_long", "Z": "bool", "P": "token"}.items():
        callbacks["get_" + tag] = [[], kind]
        callbacks["put_" + tag] = [[kind], "void"]
        functions["testClosureVr" + tag] = [["get_" + tag], kind]
        functions[f"testClosure{tag}rV"] = [["put_" + tag, kind], "void"]
        nullable.extend(["testClosureVr" + tag, f"testClosure{tag}rV"])
    callbacks["put_UL"] = [["ulong"], "void"]
    functions["testClosureULrV"] = [["put_UL", "ulong"], "void"]
    functions["testOptionalClosureBrV"] = [["put_B", "char"], "void"]
    records["callback_record"] = {"fields": ["char", "float", "int"]}
    callbacks["get_record"] = [[], "callback_record"]
    callbacks["put_record"] = [["callback_record"], "void"]
    functions["testClosureVrT"] = [["get_record"], "callback_record"]
    functions["testClosureTrV"] = [["put_record", "ref:callback_record"], "void"]
    functions["ret_f128"] = [["longdouble"], "longdouble"]
    functions["add_f128"] = [["longdouble", "longdouble"], "longdouble"]
    variables = {}
    for suffix in ("s8", "u8", "s16", "u16", "s32", "u32", "s64", "u64", "long", "ulong"):
        kind = types.get(suffix, suffix)
        name = "gvar_" + suffix
        functions[name + "_get"] = [[], kind]
        functions[name + "_set"] = [[kind], "void"]
        variables[name] = [name + "_get", name + "_set"]
    records["gstruct"] = ["ulong_long", 1]
    variables["gvar_gstruct"] = ["gvar_gstruct_get", "gvar_gstruct_set"]
    functions["gvar_gstruct_get"] = [[], "ref:gstruct"]
    functions["gvar_gstruct_set"] = [["ref:gstruct"], "void"]
    extension = build_extension(root, config, objects, log, timeout)
    callbacks["completion"] = [["cstring", "long", "uchar"], "void"]
    functions["do_work"] = [["cstring", "completion"], "int"]
    bindings = objects / "bindings.json"
    bindings.write_text(json.dumps({
        "extension": extension,
        "objects": [str(objects / f) for f in (
            "embed.o",
            "BoolTest.o", "NumberTest.o", "EnumTest.o", "BitmaskTest.o", "LastErrorTest.o", "UnionTest.o",
            "GlobalVariable.o", "PointerTest.o", "StringTest.o", "FunctionTest.o",
            "PipeHelperPosix.o", "ClosureTest.o", "StructTest.o", "VariadicTest.o")],
        "owned_string_records": ["struct_varargs_ret_struct_string"],
        "joined_notifications": {
            "testAsyncCallback": None,
            "testAsyncCallbackDelayedRegister": "testAsyncCallbackDelayedTrigger"},
        "variadic_callbacks": {"testClosureVrDva": 1, "testClosureVrILva": 2},
        "blocking_handles": {"testBlockingOpen": {
            "close": "testBlockingClose",
            "methods": {"testBlockingWR": "char", "testBlockingRW": "char",
                        "testBlockingWRva": "terminated_ints", "testBlockingRWva": "terminated_ints"}}},
        "format_outputs": {
            "pack_varargs": [["buffer_out", "string"], "void", "csiljCSILfd"],
            "pack_varargs2": [["buffer_out", "int", "string"], "int", "csiljCSILfd"]},
        "callback_tables": {"first_cb": ["add_cb", 0], "second_cb": ["add_cb", 1]},
        "stable_functions": {"testReturnsFunctionPointer": "unary"},
        "pointer_variables": {"gvar_pointer": ["gvar_pointer_get", "gvar_pointer_set"]},
        "nullable_callbacks": nullable,
        "callbacks": {**callbacks, "cb_d": [[], "double"], "cb_i": [["int"], "int"],
                      "cb_l": [["long"], "long"], "add_cb": [["int", "int"], "int"], "void_cb": [[], "void"],
                      "ld_result": [[], "longdouble"], "ld_arg": [["longdouble"], "void"]},
        "accessors": {"ptr_ret_int32_t": ["read", "int"],
                      "ptr_ret_int64_t": ["read", "long_long"],
                      "ptr_ret_pointer": ["read", "pointer"],
                      "ptr_set_pointer": ["write", "pointer"]},
        "identities": ["ret_ulong", "ret_u64"],
        "records": records, "variables": variables,
        "license": str(fixture.parent / "LICENSE.SPECS"),
        "library": "/spec/ffi/fixtures/libtest.so", "functions": functions}))
    return str(bindings)
