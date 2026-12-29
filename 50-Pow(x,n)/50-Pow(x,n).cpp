// Last updated: 29.12.2026, 16:40:14
1class Solution {
2public:
3    double myPow(double x, int n) {
4        // бинарное возведение  в степень:
5        // x ^ n =
6        // при четное степени ( x ^ 2 ) ^ ( n/ 2 )
7        // при нечетной степени x * (x ^ 2) ^ ( n - 1 / 2 )
8
9        // защита от переполнения - приводим к 64 разрядному инту
10        long long n64 = static_cast<long long>(n);
11
12        if ( n64 < 0 ) {
13            n64 = -n64;
14            //x = 1.0 / x; // x ^ -n == ( 1 / x ) ^ n
15
16        }
17
18        double result = 1.0;
19        while ( n64 > 0 ) {
20            if ( n64 % 2 == 1 ) {
21                result = result * x;
22                x = x * x;
23                n64 = n64 - 1;
24                n64 = n64 / 2;
25            } else {
26                x = x * x;
27                n64 = n64 / 2;
28            }
29        }
30        if ( n < 0 ) {
31           return 1.0 / result; 
32        }
33
34        return result;
35
36    }
37};