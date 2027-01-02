// Last updated: 02.01.2027, 14:42:51
1class Solution {
2public:
3    bool validWordSquare(vector<string>& words) {
4        
5        for (int row = 0; row < words.size(); row++ ){
6            for (int col = 0; col < words[row].size(); col++){
7                if (col >= words.size() ||
8                 row >= words[col].size() ||
9                  words[row][col] != words[col][row]){
10                    return false;
11                }
12            }
13        }
14        
15        return true;   
16    }
17};