use template_multiagent_rust_profile::catalog::CatalogService;

#[test]
fn summarize_trail_mentions_checkpoints() {
    let service = CatalogService;

    assert_eq!(
        service.summarize_trail("extension-trail", 3),
        "extension-trail requires 3 checkpoints"
    );
}
