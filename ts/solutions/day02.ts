import { readInput } from '../utils/index.ts';


async function main() {
  const instructions = await readInput(2);
  const solution1 = part1(instructions);
  console.log(solution1);
}

function part1(instructions: string): number {
  const positions: Record<string, number> = { 
    "r": 1, 
    "o": 2, 
    "y": 3, 
    "g": 4,
    "b": 5, 
    "v": 6,
  };

  let current = "r";
  let count = 0;

  for (let waypoint of instructions.trim()) {
    let now = positions[current];
    let next = positions[waypoint];

    if (!now || !next) {
      throw new Error(`unmapped instruction: ${current}, ${waypoint}`);
    }
    
    if (now < next) {
      count += next - now;
    } else if (now > next) {
      count += 6 - now;
      count += next;
    } else {
      count += 6;
    }

    current = waypoint;
  }

  return count;
}

main();
