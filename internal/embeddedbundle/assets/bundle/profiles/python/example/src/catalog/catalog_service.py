class CatalogService:
    def summarize_trail(self, trail_name: str, checkpoint_count: int) -> str:
        return f"{trail_name} requires {checkpoint_count} checkpoints"
