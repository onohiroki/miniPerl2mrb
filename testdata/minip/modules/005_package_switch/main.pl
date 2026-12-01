use strict;
use warnings;
package P1;
sub a { "a" }
package P2;
sub b { "b" }
package main;
print P1::a(), P2::b(), "\n";
