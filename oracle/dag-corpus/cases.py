import random
import sys

inp, exp = sys.argv[1:]
tests = [([], [])]
for n in (1, 2, 3, 5, 8, 13, 21, 32):
    for shape in range(5):
        for seed in range(3):
            rng = random.Random(9071 + seed + 1000 * n + shape * 100_000)
            labels = [
                ("node", "名", "λ", "branch")[i % 4] + f"_{i:02d}"
                for i in range(n)
            ]
            pred = []
            for i in range(n):
                if shape == 0:
                    linked = [i - 1] if i else []
                elif shape == 1:
                    linked = range(i)
                elif shape == 2:
                    linked = [i // 2] if i else []
                else:
                    p = 0.17 if shape == 3 else 0.43
                    linked = [j for j in range(i) if rng.random() < p]
                pred.append(set(linked))
            tests.append((labels, pred))

def closure(adj):
    out = [set(i) for i in adj]
    for k, targets in enumerate(out):
        for row in out:
            if k in row:
                row.update(targets)
    return out

def transpose(adj):
    return [{v for v, row in enumerate(adj) if u in row} for u in range(len(adj))]

def reduce(adj):
    return [
        {v for v in neigh if not any(v in adj[w] for w in neigh if v != w)}
        for neigh in adj
    ]

def topo(adj):
    result, marked = [], set()
    def visit(node):
        if node in marked:
            return
        marked.add(node)
        for next in sorted(adj[node]):
            visit(next)
        result.append(node)
    for node in range(len(adj)):
        visit(node)
    return result[::-1]

def snap(stage, labels, adj):
    as_hex = [label.encode('utf-8').hex() for label in labels]
    payload = ",".join(as_hex)
    edges = "/".join(",".join(as_hex[i] for i in sorted(row)) for row in adj)
    ordered = ",".join(as_hex[i] for i in topo(adj))
    return f"{stage}\t{int(not labels)}\t{payload}\t{edges}\t{ordered}\n"

with open(inp, "w") as x, open(exp, "w") as y:
    for labels, pred in tests:
        rules = [
            (", ".join(labels[j] for j in sorted(neighbors)) or "NONE") + " < " + label + " ;"
            for label, neighbors in zip(labels, pred)
        ]
        text = ("# Graph rule order is significant\n" + "\n".join(rules)).encode()
        x.write(f"ok\t{text.hex()}\n")
        c = closure(pred)
        t = transpose(c)
        assert closure(reduce(c)) == c and closure(reduce(t)) == t
        for stage, adj in [('original', c), ('transpose', t), ('reversed-minimal', reduce(t)), ('reduction', reduce(c))]:
            y.write(snap(stage, labels, adj))
        if len(labels) > 1:
            y.write(f"edit\t{int(len(labels) - 1 in c[0])}\t1\t0\n")
    for text in (
        "NONE < a",
        "NONE, < a;",
        "NONE ! a;",
        "a < b;",
        "NONE < a < b; a !< b;",
        "NONE < a; NONE < a;",
        "NONE < NONE;",
        "# コメント\nNONE < λ,",
    ):
        x.write(f"bad\t{text.encode().hex()}\n")
