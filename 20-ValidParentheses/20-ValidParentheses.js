// Last updated: 27.12.2026, 23:16:19
/**
 * @param {string} s
 * @return {boolean}
 */
var isValid = function(s) {
    const b=[];
    let j=0;
    a = s.split('');
    let char = "";
    for( let i=0;i<a.length;i++){
        if(b.length==0)
        {
            b.push(a[i]);
            j++;
        }else{
            ((b[j-1] == "(") && (a[i] == ")") || (b[j-1] == "{") && (a[i] == "}") || (b[j-1] == "[") && (a[i] == "]")) ?
             (()=>{b.pop();j--;})() : (()=>{b.push(a[i]); j++ ;})()
        }
    }
   return  b.length == 0 ? true : false;
};