// Last updated: 01.01.2027, 14:49:33
1// The API isBadVersion is defined for you.
2// bool isBadVersion(int version);
3
4class Solution {
5public:
6    int firstBadVersion(int n) {
7        int left = 0;
8        int right  = n;
9        while (left <= right) {
10            int mid = left + (right - left) / 2;
11            bool is =  isBadVersion(mid);
12            if  ( is && !isBadVersion(mid - 1) ) {
13                return mid;
14            } 
15            if ( !is ) {
16                left = mid + 1;
17            } else {
18                right = mid - 1;
19            }
20        }
21
22        return 0;
23    }
24};