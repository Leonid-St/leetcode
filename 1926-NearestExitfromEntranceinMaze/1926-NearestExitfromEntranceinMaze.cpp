// Last updated: 29.12.2026, 01:32:58
1class Solution {
2public:
3    int nearestExit(vector<vector<char>>& maze, vector<int>& entrance) {
4        int startY = entrance[0];
5        int startX = entrance[1];
6        
7        // auto dfs = [&](auto &self, int y, int x, int steps) -> pair<int, bool> {
8        //         if ( (startX != x || startY != y) && (y == 0 || 
9        //         x == 0 || 
10        //         y == maze.size() - 1 ||
11        //         x == maze[y].size() - 1 ))  {
12        //             return {steps, true};
13        //         }
14        //         pair<int,bool> up{};
15        //         pair<int,bool> down{};
16        //         pair<int,bool> left{};
17        //         pair<int,bool> right{};
18        //         maze[y][x] = '+';
19        //         if ( y > 0  && maze[y - 1][x] == '.' ){
20        //            up = self(self, y - 1, x, steps + 1);
21        //         }
22
23        //         if ( y + 1 < maze.size() && maze[y + 1][x] == '.' ){
24        //            down = self(self, y + 1, x, steps + 1);
25        //         }
26                
27        //         if ( x > 0 && maze[y][x - 1] == '.' ){
28        //            left = self(self, y, x - 1, steps + 1);
29        //         }
30
31        //         if ( x + 1 < maze[y].size() && maze[y][x + 1] == '.' ){
32        //            right = self(self, y, x + 1, steps + 1);
33        //         }
34        //         vector<int> answer{};
35        //         if (up.second) {
36        //             answer.emplace_back(up.first);
37        //         }
38
39        //         if (down.second) {
40        //             answer.emplace_back(down.first);
41        //         }
42
43        //         if (left.second) {
44        //             answer.emplace_back(left.first);
45        //         }
46
47        //         if (right.second) {
48        //             answer.emplace_back(right.first);
49        //         }
50
51        //         maze[y][x] = '.';
52
53        //         if (answer.empty()) {
54        //             return {-1, false};
55        //         }
56
57        //         return {*std::min_element(answer.begin(), answer.end()), true};
58        // }; 
59
60        // pair<int,bool> answer = dfs(dfs, startY, startX, 0);
61        
62        // if ( answer.second) {
63        //     return answer.first;
64        // }
65
66        // return -1;
67        // идея в том чтобы идти во все стороны в ширину
68        // попутно то что прошел делать стеной
69        // первый достигнутый выход будет всегда наименьшим
70        queue<tuple<int, int, int>> q; // y, x, steps_count
71        q.push({startY, startX, 0});
72        maze[startY][startX] = '+';
73        
74        int steps{};
75
76        while (!q.empty()) {
77            auto [y, x, step_count] = q.front(); q.pop();
78            if ( 
79                ( y != startY || x != startX ) && 
80                (y == 0 || x == 0 || y == maze.size() - 1 || x == maze[y].size() - 1 )
81            ){
82                return step_count;
83            }
84
85            //up
86            if ( ( y - 1 >= 0 )&& ( maze[y - 1][x] == '.') ){
87                q.push({y - 1, x, step_count + 1});
88                maze[y - 1][x] = '+';
89            }
90            //down
91            if ( ( y + 1 < maze.size() ) && (maze[y + 1][x] == '.') ){
92                q.push({y + 1, x, step_count + 1});
93                maze[y + 1][x] = '+';
94            }  
95            //left
96            if ( ( x - 1 >= 0 ) && ( maze[y][x - 1] == '.' )){
97                q.push({y, x - 1, step_count + 1});
98                maze[y][x - 1] = '+';
99            }
100            //right
101            if ( (x + 1 < maze[y].size()) && (maze[y][x + 1] == '.') ){
102                q.push({y, x + 1, step_count + 1});
103                maze[y][x + 1] = '+';
104            }
105
106
107        }
108
109        return -1;
110    }
111};