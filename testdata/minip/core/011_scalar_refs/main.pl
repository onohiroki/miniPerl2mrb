use strict;
use warnings;

my $x = 5;
my $r = \$x;
$$r++;
print "$x\n";
my $lit = \7;
print ref($lit), ":", $$lit, "\n";
my @refs = (\$x, \7);
print scalar(@refs), ":", ${$refs[0]}, ":", ${$refs[1]}, "\n";
