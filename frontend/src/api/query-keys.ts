export const queryKeys = {
  health: () => ["health"] as const,
  stats: () => ["stats"] as const,
  datasets: {
    all: () => ["datasets"] as const,
    list: (params: object) => ["datasets", "list", params] as const,
    facets: () => ["datasets", "facets"] as const,
    detail: (namespace: string, name: string) =>
      ["datasets", "detail", namespace, name] as const,
    splits: (namespace: string, name: string) =>
      ["datasets", "splits", namespace, name] as const,
    rows: (namespace: string, name: string, params: object) =>
      ["datasets", "rows", namespace, name, params] as const,
  },
} as const
