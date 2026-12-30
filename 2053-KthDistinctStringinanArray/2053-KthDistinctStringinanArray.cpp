// Last updated: 30.12.2026, 16:29:10
1class Solution {
2public:
3    string kthDistinct(vector<string>& arr, int k) {
4        unordered_map<string, int> m;
5        m.reserve(arr.size());
6        for (int i = 0; i < arr.size(); i++ ){
7            m[arr[i]]++;
8        }
9        int c{};
10        for (int i = 0; i < arr.size(); i++) {
11            if ( m[arr[i]] == 1 ) {
12                c++;
13                if ( c == k) {
14                    return arr[i];
15                }
16            }
17        }
18        
19        return "";
20    }
21};