export const queryKeys = {
  health: () => ["health"] as const,
  stats: () => ["stats"] as const,
  datasets: {
    all: () => ["datasets"] as const,
    list: (params: object) => ["datasets", "list", params] as const,
    facets: () => ["datasets", "facets"] as const,
    detail: (namespace: string, name: string) =>
      ["datasets", "detail", namespace, name] as const,
  },
} as const
