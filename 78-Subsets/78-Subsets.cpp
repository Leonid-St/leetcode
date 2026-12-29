// Last updated: 29.12.2026, 23:49:38
1class Solution {
2public:
3    vector<vector<int>> subsets(vector<int>& nums) {
4        // число комбинаций 2^n значит можно перебрать 
5        // все комбинации битовой маской от 0 до 2 ^ n
6        vector<vector<int>> answer{};
7        long long combinations = 1 << nums.size();
8        for (long long mask = 0; mask < combinations; mask++) {
9            vector<int> subset{};
10
11            for (long long i = 0; i < nums.size() ; i++ ) {
12                if ( (mask >> i ) & 1) {
13                    subset.emplace_back(nums[i]);
14                }
15            }
16            answer.emplace_back(subset);
17        } 
18
19        return answer;
20    }
21};