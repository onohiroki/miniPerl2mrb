use strict;
use warnings;

my @a = (10, 20, 30);
my $n = @a;
my $last = (1, 2, 3);
my ($x, $y) = @a;
my ($first, @rest) = @a;
print "$n|$last|$x|$y|$first|", join(",", @rest), "\n";
print scalar(@a), "\n";
sub ctx { return wantarray ? ("list", scalar(@_)) : "scalar"; }
my @l = ctx(1, 2);
my $s = ctx(1, 2);
print join(",", @l), "|", $s, "\n";
