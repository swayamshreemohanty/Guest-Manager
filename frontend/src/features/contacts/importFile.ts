export const ACCEPTED_IMPORT_EXTENSIONS = ['.vcf', '.csv', '.xlsx']
const MAX_BYTES = 10 * 1024 * 1024

/** Returns an error message, or null when the file can be uploaded. */
export function validateImportFile(file: File): string | null {
  const name = file.name.toLowerCase()
  if (!ACCEPTED_IMPORT_EXTENSIONS.some((ext) => name.endsWith(ext))) return 'Choose a .vcf, .csv or .xlsx file.'
  if (file.size > MAX_BYTES) return 'The file is larger than 10 MB.'
  return null
}

