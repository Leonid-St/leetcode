// Last updated: 29.12.2026, 02:08:31
1class Solution {
2public:
3    int orangesRotting(vector<vector<int>>& grid) {
4        bool no_op{};
5        int minutes{};
6        while (!no_op) {
7
8            no_op = true;
9            
10            vector<vector<int>> state(grid);
11
12            for (int y = 0; y < grid.size(); y++ ) {
13                for (int x = 0; x < grid[y].size(); x++){
14                    if ( grid[y][x] == 2 ) {
15                        if ( y - 1 >= 0 && grid[y - 1][x] == 1)  {
16                            state[y - 1][x] = 2;
17                            no_op = false;
18                        } 
19                        if ( y + 1 < grid.size() && grid[y + 1][x] == 1) {
20                            state[y + 1][x] = 2;
21                            no_op = false;
22                        }
23
24                        if ( x - 1 >= 0 && grid[y][x - 1] == 1){
25                            state[y][x - 1] = 2;
26                            no_op = false; 
27                        }
28                    
29                        if ( x + 1 < grid[y].size() && grid[y][x + 1] == 1){
30                            state[y][x + 1] = 2;
31                            no_op = false; 
32                        }
33                    }
34                }
35            }
36            if (!no_op) {
37                ++minutes;
38            }  
39
40            grid = state;
41        }
42
43        for (int y = 0; y < grid.size(); y++ ) {
44            for (int x = 0; x < grid[y].size(); x++){
45                if (grid[y][x] == 1){
46                    return -1;
47                }
48            }
49        }
50    
51    return minutes;
52    }
53};