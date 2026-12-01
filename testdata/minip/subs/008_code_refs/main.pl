use strict;
use warnings;

sub twice { my $x = shift; return $x * 2; }
my $r = \&twice;
print ref($r), ":", $r->(5), "\n";

my %ops = (
    add => sub { $_[0] + $_[1] },
    mul => sub { $_[0] * $_[1] },
);
print $ops{add}->(2, 3), ",", $ops{mul}->(2, 3), "\n";
