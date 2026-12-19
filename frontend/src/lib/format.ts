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

const LICENSE_LABELS: Record<string, string> = {
  "apache-2.0": "Apache 2.0",
  mit: "MIT",
  "cc-by-4.0": "CC BY 4.0",
  "cc-by-sa-4.0": "CC BY-SA 4.0",
  "cc-by-nc-4.0": "CC BY-NC 4.0",
  "cc-by-nc-sa-4.0": "CC BY-NC-SA 4.0",
  "cc0-1.0": "CC0 1.0",
  openrail: "OpenRAIL",
  other: "Other",
  unknown: "Unknown",
}

export function formatLicense(license: string): string {
  const normalized = license.trim().toLowerCase()

  return LICENSE_LABELS[normalized] ?? license.trim().toUpperCase()
}

const dateTimeFormatter = new Intl.DateTimeFormat("en", {
  dateStyle: "medium",
  timeStyle: "short",
})

export function formatDateTime(value: string): string {
  const date = new Date(value)

  if (Number.isNaN(date.getTime())) {
    return value
  }

  return dateTimeFormatter.format(date)
}
