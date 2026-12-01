use strict;
use warnings;
my $r = [1, 2];
my @a = $r->@*;
print scalar(@a);
