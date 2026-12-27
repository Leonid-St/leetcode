// Last updated: 27.12.2026, 23:04:46
class Solution {
public:
    vector<int> toggleLightBulbs(vector<int>& bulbs) {
        array<bool, 101> arr{}; 
        //arr.fill(false);
        for (const auto& b: bulbs){
            arr[b] = !arr[b];
        }

        vector<int> answer{};

        for (int i = 1; i < 101; i++){
            if (arr[i] == 1) {
                answer.emplace_back(i);
            }
        }

        return answer;
    }
};