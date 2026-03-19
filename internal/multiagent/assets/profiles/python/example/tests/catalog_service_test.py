from src.catalog.catalog_service import CatalogService


def test_summarize_trail_mentions_checkpoints() -> None:
    service = CatalogService()

    assert service.summarize_trail("extension-trail", 3) == (
        "extension-trail requires 3 checkpoints"
    )
