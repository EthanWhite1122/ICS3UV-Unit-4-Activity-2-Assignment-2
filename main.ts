/**
 * @author Ethan White
 * @version 1.0.0
 * @date 2025-12-08
 * @filevoverview This program will take a starting value ending value and interest rate and tell you how many years it take to get for the start value to the end value
 */

const startInput = prompt("Enter starting bank amount:");
const rateInput = prompt("Enter yearly interest rate (percent):");
const neededInput = prompt("Enter amount needed for post-secondary:");

let balance = Number(startInput);
const rate = Number(rateInput) / 100;
const needed = Number(neededInput);

let years = 0;

while (balance < needed) {
  balance += balance * rate;
  years++;
}

console.log("It will take " + years + " years to reach the required amount.");

console.log("\nDone.")