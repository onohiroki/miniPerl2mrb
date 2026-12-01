use strict;
use warnings;

my $x = 1;
{
    my $x = 2;
    print "$x\n";
}
print "$x\n";
for my $x (3..4) { print "$x"; }
print "\n";
print "$x\n";
