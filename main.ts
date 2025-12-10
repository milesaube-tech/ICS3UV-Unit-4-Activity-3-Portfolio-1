/**
 * @author Miles Aube
 * @version 1.0.0
 * @date 2025-12-10
 * @fileoverview This program stores and displays a list of best friends in forward and reverse order.
 */

// constants and variables
const friends: string[] = new Array(10);

// input
for (let index = 0; index < 10; index++) {
  friends[index] = String(prompt(`Enter friend #${index + 1} (oldest → newest): `) || "");
}

// output (forward)
console.log("\nHere is your list of best friends in order of length of friendship starting from oldest friend to newest friend:");

let forwardOutput: string = "";

for (let index = 0; index < 10; index++) {
  forwardOutput = forwardOutput + friends[index];

  if (index < 9) {
    forwardOutput = forwardOutput + ", ";
  } else {
    forwardOutput = forwardOutput + ".";
  }
}

console.log(forwardOutput);

// output (reverse)
console.log("Here is your list of best friends in reverse order of length of friendship starting from newest friend to oldest friend:");

let reverseOutput: string = "";

for (let index = 9; index >= 0; index--) {
  reverseOutput = reverseOutput + friends[index];

  if (index > 0) {
    reverseOutput = reverseOutput + ", ";
  } else {
    reverseOutput = reverseOutput + ".";
  }
}

console.log(reverseOutput);

console.log("\nDone.");