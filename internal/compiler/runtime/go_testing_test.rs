// Append this authored positive unit module to genericTestingRuntime() in a
// private Rust test crate; it is not included in the emitted user project.
#[cfg(test)]
mod testing_runtime_tests {
    use super::{Site, Suite, T, TestEvent};

    #[test]
    fn copied_handles_share_failure_state_and_preserve_child_order() {
        let root = T::root(b"TestOrdinary".to_vec());
        let alias = root.clone();
        assert!(root.same(&alias));
        assert!(root.run(b"first case", |child| {
            child.helper(Site { symbol: 7, file: 2, offset: 9 });
            child.log(b"ordinary raw message".to_vec(), Site { symbol: 7, file: 2, offset: 15 });
            assert_eq!(child.name(), b"TestOrdinary/first_case".to_vec());
            assert!(!child.failed());
        }));
        assert!(!root.run(b"second", |child| {
            let another = child.clone();
            another.error(b"recorded child status".to_vec(), Site::default());
            assert!(child.failed());
            assert!(alias.failed());
        }));
        assert!(root.failed());
        assert!(!root.finish());
        let report = root.report();
        assert!(report.finished && report.failed);
        assert_eq!(report.children.len(), 2);
        assert_eq!(report.children[0].helpers, vec![7]);
        assert_eq!(report.children[0].logs[0].text, b"ordinary raw message\n".to_vec());
        assert!(report.children[1].finished && report.children[1].failed);
    }

    #[test]
    fn completed_child_log_goes_to_active_parent() {
        let root = T::root(b"TestParent".to_vec());
        let mut completed = T::default();
        assert!(root.run(b"child", |child| { completed = child; }));
        completed.log(b"late child log".to_vec(), Site::default());
        assert!(root.finish());
        let report = root.report();
        assert_eq!(report.logs[0].text, b"late child log\n".to_vec());
        assert!(report.children[0].logs.is_empty());
    }

    #[test]
    fn subtest_names_follow_go_whitespace_deduplication_and_explicit_suffix_collision() {
        let root = T::root(b"TestNames".to_vec());
        for raw in [
            b"case".as_slice(), b"case".as_slice(), b"case#01".as_slice(),
            b"".as_slice(), b"".as_slice(), "a\u{00a0}b".as_bytes(), b"x\xff".as_slice(),
        ] {
            assert!(root.run(raw, |_| {}));
        }
        assert!(root.finish());
        let names: Vec<Vec<u8>> = root.report().children.into_iter().map(|c| c.name).collect();
        assert_eq!(names, vec![
            b"TestNames/case".to_vec(),
            b"TestNames/case#01".to_vec(),
            b"TestNames/case#01#01".to_vec(),
            b"TestNames/#00".to_vec(),
            b"TestNames/#01".to_vec(),
            b"TestNames/a_b".to_vec(),
            "TestNames/x\u{fffd}".as_bytes().to_vec(),
        ]);
    }

    #[test]
    fn repeated_declared_root_names_share_only_subtest_uniqueness() {
        let suite = Suite::default();
        let first = suite.root(b"TestSame".to_vec());
        let second = suite.root(b"TestSame".to_vec());
        assert_eq!(first.name(), second.name());
        assert!(!first.same(&second));
        assert!(first.run(b"child", |_| {}));
        assert!(first.finish());
        assert!(second.run(b"child", |_| {}));
        assert!(second.finish());
        assert_eq!(first.report().children[0].name, b"TestSame/child".to_vec());
        assert_eq!(second.report().children[0].name, b"TestSame/child#01".to_vec());
    }

    #[test]
    fn ordinary_live_execution_records_nested_boundaries() {
        let suite = Suite::default();
        let root = suite.root(b"TestOrdered".to_vec());
        assert!(root.execute(|actual| {
            assert!(actual.run(b"child", |child| {
                assert!(child.run(b"nested", |_| {}));
            }));
            assert!(actual.run(b"another", |_| {}));
        }));
        let event = |name: &[u8], action| TestEvent { name: name.to_vec(), action };
        assert_eq!(suite.events(), vec![
            event(b"TestOrdered", "run"),
            event(b"TestOrdered/child", "run"),
            event(b"TestOrdered/child/nested", "run"),
            event(b"TestOrdered/child/nested", "pass"),
            event(b"TestOrdered/child", "pass"),
            event(b"TestOrdered/another", "run"),
            event(b"TestOrdered/another", "pass"),
            event(b"TestOrdered", "pass"),
        ]);
    }

}
