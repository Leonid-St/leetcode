// Last updated: 30.12.2026, 16:28:03
1class Solution {
2public:
3    string kthDistinct(vector<string>& arr, int k) {
4        unordered_map<string, pair<int, int>> m;
5        m.reserve(arr.size());
6        for (int i = 0; i < arr.size(); i++ ){
7            m[arr[i]].first++;
8            m[arr[i]].second = i;
9        }
10        int c{};
11        for (int i = 0; i < arr.size(); i++) {
12            if ( m[arr[i]].first == 1 ) {
13                c++;
14                if ( c == k) {
15                    return arr[i];
16                }
17            }
18        }
19        
20        return "";
21    }
22};