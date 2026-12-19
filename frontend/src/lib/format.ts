const compactNumber = new Intl.NumberFormat("en", {
  notation: "compact",
  maximumFractionDigits: 1,
})

const fullNumber = new Intl.NumberFormat("en")

export function formatCompactNumber(value: number): string {
  return compactNumber.format(value)
}

export function formatNumber(value: number): string {
  return fullNumber.format(value)
}

const TASK_LABELS: Record<string, string> = {
  "automatic-speech-recognition": "Speech recognition",
  "text-to-speech": "Text to speech",
  translation: "Translation",
  "text-generation": "Text generation",
  "text-classification": "Text classification",
  "token-classification": "Token classification",
  "sentence-similarity": "Sentence similarity",
  summarization: "Summarization",
  "question-answering": "Question answering",
  other: "Other",
}

const MODALITY_LABELS: Record<string, string> = {
  text: "Text",
  audio: "Audio",
  image: "Image",
  video: "Video",
  tabular: "Tabular",
  multimodal: "Multimodal",
}

export function formatTaskLabel(task: string): string {
  return TASK_LABELS[task] ?? task
}

export function formatModality(modality: string): string {
  return MODALITY_LABELS[modality] ?? modality
}
