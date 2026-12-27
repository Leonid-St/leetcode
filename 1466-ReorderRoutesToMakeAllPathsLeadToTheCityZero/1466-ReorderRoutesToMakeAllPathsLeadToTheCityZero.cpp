// Last updated: 27.12.2026, 23:07:55
class Solution {
public:
    int minReorder(int n, vector<vector<int>>& connections) {

        // какая логика при решении задачи присутствует
        // 1) если у нас n вершин и n-1 версин
        // и при этом только одна дорога между вершинами то 
        //  граф является деревом

        // 2) если мы превратим граф из направленного в ненаправленный а 
        // но при этом взвесим граф таким образом что
        // направления от 0 будет стоить 1
        // а в правильном направлении 0 - будет стоить 0
        // то при dfs\ bfs проходе графа от 0 
        // мы при вычислении общей стоимости всего обхода графа 
        // получим ответ

        std::vector<std::vector<std::pair<int, int>>> weighted(n);
        for ( const auto& edge : connections){
            weighted[edge[0]].emplace_back( edge[1], 1);
            weighted[edge[1]].emplace_back( edge[0], 0);
        }

        auto dfs = [&](auto &&self, int node, int parent) -> int {    
            int answer{}; 
            for (const auto& [dst, cost]: weighted[node]) {
                if ( parent == dst) { continue; };
                answer += cost + self(self, dst, node);
            }
            
            return answer;
        };

        return dfs(dfs, 0, -1);
    }
};
