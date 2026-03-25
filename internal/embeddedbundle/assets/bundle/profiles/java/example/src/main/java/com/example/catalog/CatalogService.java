package com.example.catalog;

public final class CatalogService {
  public String summarizeTrail(String trailName, int checkpointCount) {
    return trailName + " requires " + checkpointCount + " checkpoints";
  }
}
