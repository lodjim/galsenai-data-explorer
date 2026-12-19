export const queryKeys = {
  health: () => ["health"] as const,
  stats: () => ["stats"] as const,
  datasets: {
    all: () => ["datasets"] as const,
    list: (params: object) => ["datasets", "list", params] as const,
  },
} as const
