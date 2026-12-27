// Last updated: 27.12.2026, 23:06:31
class Solution {
public:
    long long appealSum(string s) {
        // нужно найти сумму всех уникальных символов в каждой подстроке  
        // считаем вклад каждого символа в общую сумму
        // для этого мы для каждого s[i] должны понять когда последний раз 
        // встречался символ s[i] и определить это левой границей вклада
        // left := last[ s[i] ]  если не встречался то -1
        // правой границей вклада будет весь остальной массив right := len(s) - i
        // вклад contribI :=  это любое число от last до  i перемноженное на все числа 
        // от i  до конца значит 
        // contribI := ( i - last[ s[c]] ) * ( i - right )
        //
        std::vector<int> last(26, -1);
        
        long long answer{};
        int n = s.size();
        for ( std::size_t i = 0; i < s.size(); i++) {
            answer += (i - last[ s[i] - 'a' ]) * (n - i); 
            last[ s[i] - 'a' ] = i;
        }

        return answer;
    }
};