// Last updated: 27.12.2026, 23:04:41
class Solution {
public:
    string trafficSignal(int timer) {
        return (timer == 0 ? "Green":
            timer == 30 ? "Orange":
            timer > 30 && timer <= 90 ?"Red":
            "Invalid");
    }   
};