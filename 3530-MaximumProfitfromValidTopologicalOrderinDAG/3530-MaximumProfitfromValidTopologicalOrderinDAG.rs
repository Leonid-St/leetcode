// Last updated: 29.12.2026, 23:31:05
1impl Solution {
2    pub fn max_profit(n: i32, edges: Vec<Vec<i32>>, score: Vec<i32>) -> i32 {
3        let n = n as usize;
4        let mut pre = vec![0usize; n];
5        for e in edges {
6            pre[e[1] as usize] |= 1 << e[0];
7        }
8
9        let mut f = vec![-1; 1 << n];
10        f[0] = 0;
11        for s in 0..f.len() {
12            if f[s] == -1 {
13                continue;
14            }
15            let pos = s.count_ones() as i32 + 1;
16            for v in 0..n {
17                if s >> v & 1 != 0 || s & pre[v] != pre[v] {
18                    continue;
19                }
20                let t = s | (1 << v);
21                f[t] = f[t].max(f[s] + pos * score[v]);
22            }
23        }
24        f[(1 << n) - 1]
25    }
26}