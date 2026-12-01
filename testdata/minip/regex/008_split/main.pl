use strict;
use warnings;

my @a = split /,/, "a,b,,c,";
print join("|", @a), "\n";
my @b = split /,/, "a,b,,c,", -1;
print join("|", @b), "\n";
my @c = split ' ', "  a  b  c  ";
print join(",", @c), "\n";
my @d = split //, "abc";
print join(",", @d), "\n";
