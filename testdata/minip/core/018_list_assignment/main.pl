use strict;
use warnings;

my ($a, $b) = (1, 2);
($a, $b) = ($b, $a);
print "$a,$b\n";
my @x = (1, 2, 3);
my ($first, @rest) = @x;
print "$first|", join(",", @rest), "\n";
my %h = (a => 1, b => 2, c => 3);
my @pairs = %h;
print scalar(@pairs), "\n";
my ($only) = (9, 8, 7);
print "$only\n";
