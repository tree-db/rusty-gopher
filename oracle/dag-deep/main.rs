use go2rust_output::{go_string::Str, PACKAGE as dg};
use std::io::{self, Write};

type Graph = go2rust_output::go_ptr::Ptr<dg::g_Graph>;

fn s(text: &str) -> Str {
    Str::new(text.as_bytes())
}

fn add_edge(g: &Graph, from: &str, to: &str) {
    dg::g_Graph::g_AddEdge(g.clone(), s(from), s(to));
}

fn report(out: &mut impl Write, stage: &str, graph: Graph, expect: &[String]) {
    let order = dg::g_Graph::g_Topo(graph);
    assert_eq!(order.len(), expect.len() as i64);
    for (i, want) in expect.iter().enumerate() {
        let got = order.get(i);
        assert_eq!(got.bytes(), want.as_bytes());
        writeln!(out, "{stage}\t{i}\t{want}").unwrap();
    }
}

fn main() {
    let mut out = io::BufWriter::new(io::stdout().lock());
    let chain = dg::g_newGraph();
    let mut labels = Vec::<String>::new();
    for i in 0..50000 {
        let label = format!("n{i:05}");
        assert!(dg::g_Graph::g_addNode(chain.clone(), s(&label)));
        if let Some(last) = labels.last() {
            add_edge(&chain, last, &label);
        }
        labels.push(label);
    }
    report(&mut out, "chain", chain, &labels);
    let branch = dg::g_newGraph();
    for label in [
        "root",
        "left",
        "right",
        "join",
        "leaf-left",
        "leaf-right",
        "tip",
        "separate",
    ] {
        assert!(dg::g_Graph::g_addNode(branch.clone(), s(label)));
    }
    for (from, to) in [
        ("root", "right"),
        ("root", "left"),
        ("left", "leaf-left"),
        ("left", "join"),
        ("right", "leaf-right"),
        ("right", "join"),
        ("join", "tip"),
    ] {
        add_edge(&branch, from, to);
    }
    let expected = [
        "separate",
        "root",
        "right",
        "leaf-right",
        "left",
        "leaf-left",
        "join",
        "tip",
    ]
    .map(str::to_owned);
    report(&mut out, "branch", branch, &expected);
    out.flush().unwrap();
}
