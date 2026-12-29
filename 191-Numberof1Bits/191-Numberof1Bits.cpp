// Last updated: 29.12.2026, 19:35:36
1class Solution {
2public:
3    int hammingWeight(int n) {
4        int answer{};
5        while ( n > 0 ) {
6            if (n & 1){
7                answer++;
8            }
9            n = n >> 1;
10        }    
11
12        return answer;
13    }
14};