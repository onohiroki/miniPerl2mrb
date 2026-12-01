use strict;
use warnings;
my %h = (a => 1, b => 2);
my @a = @h{qw(a b)};
print join(",", @a);
