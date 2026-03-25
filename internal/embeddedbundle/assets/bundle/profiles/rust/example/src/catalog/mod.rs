pub struct CatalogService;

impl CatalogService {
    pub fn summarize_trail(&self, trail_name: &str, checkpoint_count: usize) -> String {
        format!("{trail_name} requires {checkpoint_count} checkpoints")
    }
}
