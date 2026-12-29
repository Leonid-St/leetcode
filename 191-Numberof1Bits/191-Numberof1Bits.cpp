// Last updated: 29.12.2026, 19:57:52
1class Solution {
2public:
3    int hammingWeight(int n) {
4        int answer{};
5        while ( n > 0 ) {
6            // if (n & 1){
7            //     answer++;
8            // }
9            // n = n >> 1;
10            answer++;
11            n = n & ( n - 1);
12        }    
13
14        return answer;
15    }
16};