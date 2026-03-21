export interface CatalogItem {
  id: string;
  title: string;
  published: boolean;
}

export function listPublished(items: CatalogItem[]): CatalogItem[] {
  return items.filter((item) => item.published);
}
