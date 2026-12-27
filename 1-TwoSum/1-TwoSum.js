// Last updated: 27.12.2026, 23:16:56
/**
 * @param {number[]} nums
 * @param {number} target
 * @return {number[]}
 */
var twoSum = function (nums, target) {
  let n1 = 0;
  let n2 = 0;
  for (let i = 0; i < nums.length; i++) {
    for (let j = i + 1; j < nums.length; j++) {
      if (
        nums[i] + nums[j] === target
      ) {
        return [i, j]
      }
    }
  }

};