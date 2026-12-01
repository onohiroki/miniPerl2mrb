use strict;
use warnings;

my $x = 1;
$x += 2;
$x *= 3;
$x -= 1;
$x /= 2;
print "$x\n";
$x %= 3;
print "$x\n";

my $s = "a";
$s .= "b";
$s x= 2;
print "$s\n";

my $n = 2;
$n **= 3;
print "$n\n";

my $v;
$v //= "d";
print "$v\n";
$v ||= "e";
print "$v\n";
my $w = 1;
$w &&= 2;
print "$w\n";

my $bits = 1;
$bits <<= 3;
$bits |= 1;
$bits &= 9;
$bits ^= 3;
$bits >>= 1;
print "$bits\n";
