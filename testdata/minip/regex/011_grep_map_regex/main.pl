use strict;
use warnings;

my @a = qw(foo bar baz);
my @b = grep { /ba/ } @a;
print join(",", @b), "\n";
my @c = map { /(.)/ ? $1 : "" } @a;
print join(",", @c), "\n";
my @d = sort { $a cmp $b } grep { length($_) == 3 } @a;
print join(",", @d), "\n";
