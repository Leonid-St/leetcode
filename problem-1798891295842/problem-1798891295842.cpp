// Last updated: 02.01.2027, 15:01:35
1class Solution {
2public:
3    int secondHighest(string s) {
4        int first = -1;
5        int second = -1;
6        for( char c : s) {
7            if ( c >= '0' && c <= '9') {
8                int n = c - '0';
9                if (n > first) {
10                    second = first;
11                    first = n;
12                } else if (n < first && n > second) {
13                    second = n;
14                }
15            }
16            
17        }
18        return second;
19    }
20};