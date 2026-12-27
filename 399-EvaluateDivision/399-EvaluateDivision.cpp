// Last updated: 27.12.2026, 23:11:48
class Solution {
public:
    vector<double> calcEquation(
        vector<vector<string>>& equations,
        vector<double>& values,
        vector<vector<string>>& queries) {
        // a/c = a/b * b/c
        // обозначаем каждую переменую как вершину графа
        //
        // обозначаем деление как взвешенный переход от вершины к вершине 
        
        // значит запрос в queries a/b это a= srd b = dst и поход от a до b перемножаем все веса
        // сперва строим матрицу смежности в весом
        // лист листов тюплов
        //
        unordered_map<string, unordered_map<string, double>> m_w{};

        for (int i = 0; i < equations.size(); i++){
            string a = equations[i][0];
            string b = equations[i][1];
            double v = values[i];
            m_w[a][b] = v;
            m_w[b][a] = 1/v;
        }

        vector<double> answer{};

        auto dfs = [&](string src, string dst) -> void {
            if (m_w.find(src) == m_w.end() || m_w.find(dst) == m_w.end()){
                answer.emplace_back(-1.0);
                return;
            }

            if (src == dst) {
                answer.emplace_back(1.0);
                return;
            }

            unordered_map<string, bool> visited;

            queue<pair<string, double>> q;

            q.push(pair{src, 1.0});

            visited[src] = true;

            while (!q.empty()) {
                auto [node, product] = q.front();
                q.pop();
                for (const auto &[n, cost]: m_w[node]) {
                    if ( visited[n] ){
                        continue;
                    }

                    visited[n] = true;
                    
                    if (n == dst) {
                        answer.emplace_back(product * cost);
                        return;
                    } else {
                        q.push(pair{n,product * cost});
                    }
                }
            }
            answer.emplace_back(-1.0);
        };

        for (int i = 0; i < queries.size(); i++) {
            dfs(queries[i][0],queries[i][1]);
        }

        return answer;
    }
};