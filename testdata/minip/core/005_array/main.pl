use strict;
use warnings;

my @a = (1, 2, 3);
push @a, 4, 5;
print join(",", @a), "\n";
print pop(@a), "|", join(",", @a), "\n";
unshift @a, 0;
print join(",", @a), "\n";
print shift(@a), "|", join(",", @a), "\n";
splice @a, 1, 2, 9, 8;
print join(",", @a), "\n";
print $a[-1], "|", $#a, "\n";
my @b = reverse @a;
print join(",", @b), "\n";
my @c = (1..5);
print join(",", @c[1, 3]), "\n";
