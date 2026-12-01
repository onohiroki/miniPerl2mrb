use strict;
use warnings;

{
    package MathUtil;
    sub double { return $_[0] * 2; }
    sub add { return $_[0] + $_[1]; }
}
print MathUtil::double(5), ",", MathUtil::add(2, 3), "\n";
