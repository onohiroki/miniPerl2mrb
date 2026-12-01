use strict;
use warnings;

{
    package Util;
    sub add { $_[0] + $_[1] }
}
{
    package Main2;
    sub run { return Util::add(2, 3); }
}
print Main2::run(), "\n";
