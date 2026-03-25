package com.example.catalog;

import static org.junit.jupiter.api.Assertions.assertEquals;

import org.junit.jupiter.api.Test;

class CatalogServiceTest {
  @Test
  void summarizeTrailMentionsCheckpoints() {
    CatalogService service = new CatalogService();

    assertEquals(
        "extension-trail requires 3 checkpoints",
        service.summarizeTrail("extension-trail", 3));
  }
}
