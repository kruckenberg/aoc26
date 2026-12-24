import { readInputAsArray } from "../utils/index.ts";

/**
 * Solution for AoC 2026 Day 1, Part 1
 * Reads a list of newline separated numeric IDs, finds the most frequent, and returns
 * the product of the three most frequent.
 *
 * @param relativePath path to data file
 */
async function main(): Promise<void> {
  let ids = (await readInputAsArray(1)).map((id) => Number(id));

  if (ids.length === 0) {
    throw new Error("Could not read or parse input");
  }

  const frequencyMap = ids.reduce((m, id) => {
    m.set(id, (m.get(id) ?? 0) + 1);
    return m;
  }, new Map<number, number>());

  const sortedDesc = [...frequencyMap].sort((a, b) => b[1] - a[1]).map((entry) => entry[0]);
  const most = productOfIDs(sortedDesc.slice(0, 3));
  const least = productOfIDs(sortedDesc.slice(sortedDesc.length - 3));

  console.log("most frequent: ", most);
  console.log("least frequent: ", least);
}

function productOfIDs(ids: number[]): number {
  return ids.reduce((product, id) => product * id, 1)
}

main();
