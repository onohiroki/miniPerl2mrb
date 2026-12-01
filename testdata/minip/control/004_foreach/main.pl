use strict;
use warnings;

my @a = (1, 2, 3);
for my $x (@a) { print $x; }
print "\n";
for (@a) { $_ *= 2; }
print join(",", @a), "\n";
my @b = qw(a b);
foreach my $v (@b) { print uc($v); }
print "\n";
for my $i (0..2) { print $i; }
print "\n";
