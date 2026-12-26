export async function readInput(day: number): Promise<string> {
  const relativePath = `../../input/day${String(day).padStart(2, "0")}.txt`;
  const pathToData = new URL(relativePath, import.meta.url);

  return Bun.file(pathToData).text();
}

export async function readInputAsArray(day: number): Promise<string[]> {
  try {
    const input = await readInput(day);

    return input
      .replaceAll("\r\n", "\n")
      .trim()
      .split("\n")
      .map((ea) => ea.trim())
  } catch (err) {
    return []
  }
}
