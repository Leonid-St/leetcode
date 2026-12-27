// Last updated: 27.12.2026, 23:07:25
/**
 * @param {string} word1
 * @param {string} word2
 * @return {string}
 */
var mergeAlternately = function (word1, word2) {
  let j1 = 0, j2 = 0;
  let s = "";
  while ((j1 !== word1.length) || (j2 !== word2.length)) {
    if (j1 !== word1.length) {
      s += word1[j1];
      j1++;
    }
    if (j2 !== word2.length) {
      s += word2[j2];
      j2++;
    }

  }
  return s;
};