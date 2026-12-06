import json

names = ["length", "constructor", "prototype", "0", "1", "/", "toString", "name",
         "value", "on", "emit", "data", "id", "host", "port", "token", "user",
         "password", "then", "next", "resolve", "join", "map", "filter", "push",
         "pop", "keys", "values", "call", "apply", "bind", "target", "source",
         "default", "class", "function", "return", "new", "delete", "typeof",
         "void", "in", "of", "instanceof", "__proto__", "hasOwnProperty", "Symbol",
         "Object", "Array", "String", "Number", "Boolean", "Promise", "JSON",
         "Math", "Date", "RegExp", "Error", "Buffer", "process", "require",
         "module", "exports", "global", "this", "true", "false", "null",
         "undefined", "NaN", "Infinity"]

out = "/home/kingpin/Documents/WUZEN0/WUZEN/recovered/probe_test.js"
with open(out, "w", encoding="utf-8") as f:
    for n in names:
        if n.isidentifier():
            f.write(f"function p_{n}(o) {{ return o.{n}; }}\n")
        else:
            f.write(f"function p_hex_{n.encode('utf-8').hex()}(o) {{ return o[{json.dumps(n)}]; }}\n")
    f.write("function __runAll(o){\n")
    for n in names:
        fn = f"p_{n}" if n.isidentifier() else "p_hex_" + n.encode("utf-8").hex()
        f.write(f"  {fn}(o);\n")
    f.write("}\n__runAll({});\n")
print(len(names), "names ->", out)
