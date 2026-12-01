use strict;
use warnings;

my @a = (3, 1, 2);
my @b = sort { $a <=> $b } @a;
print join(",", @b), "\n";

my @s = qw(bb a ccc);
my @c = sort { length($a) <=> length($b) || $a cmp $b } @s;
print join(",", @c), "\n";
