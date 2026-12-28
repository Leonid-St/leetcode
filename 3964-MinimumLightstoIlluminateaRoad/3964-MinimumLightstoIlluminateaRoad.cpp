// Last updated: 28.12.2026, 19:41:27
1class Solution {
2public:
3    int minLights(vector<int>& lights) {
4        //make all available position visible without any additional bulb
5        vector<int> target(lights);
6        for (int i = 0; i < lights.size(); i++ ){
7            if ( lights[i] != 0 ) {
8
9                // to left
10                int j = i - 1; 
11                int far = lights[i];
12                while( j >= 0 && far > 0 && lights[j] <= far) {
13                    far--;
14                    target[j] = 1;
15                    j--;
16                }
17                
18                // to right
19                j = i + 1; 
20                far = lights[i];
21                while( j < lights.size() && far > 0 && lights[j] <= far) {
22                    far--;
23                    target[j] = 1;
24                    j++;
25                }
26            }
27        }
28
29
30        // place the bulb to holes
31        int answer = 0;
32        for ( int i = 0; i < target.size(); i++) {
33            if (target[i] == 0) {
34                target[i] = 1;
35                if (i + 1 <= target.size() - 1 && target[i + 1] == 0) {
36                    target[i + 1] = 1;
37                    if (i + 2 <= target.size() - 1 && target[i + 2] == 0) {
38                        target[i + 2] = 1;
39                    }
40                }
41                answer++; 
42            }
43        }
44
45        return answer;        
46    }
47};