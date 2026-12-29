// Last updated: 29.12.2026, 20:24:27
1class Solution {
2public:
3    vector<int> countBits(int n) {
4        vector<int> answer(n + 1);
5        // auto get1 = [](int x)->int {
6        //     int number{};
7        //     while (x > 0){
8        //         if (x & 1) {
9        //             number++;
10        //         }
11        //         x = x >> 1;
12        //     }
13        //     return number; 
14        // };
15        // for (int i = 0; i <= n ; i++){
16        //     answer[i] = get1(i);
17        // }
18        
19        // return answer;
20
21        for (int i = 1; i <= n; i++ ) {
22            answer[i] = answer[ i & (i - 1) ] + 1;
23        }
24        return answer;
25    }
26}; 