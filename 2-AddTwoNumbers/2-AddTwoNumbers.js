// Last updated: 27.12.2026, 23:16:54

function ListNode(val, next) {
  this.val = (val === undefined ? 0 : val)
  this.next = (next === undefined ? null : next)
}

/**
 * @param {ListNode} l1
 * @param {ListNode} l2
 * @return {ListNode}
 */
var addTwoNumbers = function (l1, l2) {
  const a1 = [];
  const a2 = [];
  let curL = l1;
  while (true) {
    a1.push(curL.val);
    if (curL.next === null) break;
    curL = curL.next;
  }
  curL = l2;
  while (true) {
    a2.push(curL.val);
    if (curL.next === null) break;
    curL = curL.next
  }
  let num1 = "";
  for (let i = a1.length - 1; i >= 0; i--) {
    num1 += a1[i].toString();
  }
  let num2 = "";
  for (let i = a2.length - 1; i >= 0; i--) {
    num2 += a2[i].toString();
  }
  let sum = BigInt(BigInt(num1)) + (BigInt(num2));
  const res = sum.toString().split('').map((x) => parseInt(x)).reverse();
  const head = new ListNode(res.shift());
  let prev = head;
  let curr;
  while (res.length) {
    curr = new ListNode(res.shift());
    prev.next = curr;
    prev = curr;
  }
  return head;
}

