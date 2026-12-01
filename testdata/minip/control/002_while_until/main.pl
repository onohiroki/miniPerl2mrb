use strict;
use warnings;

my $i = 0;
while ($i < 3) { print $i; $i++; }
print "\n";
my $j = 3;
until ($j == 0) { print $j; $j--; }
print "\n";
my $k = 0;
do { print $k; $k++; } while ($k < 3);
print "\n";
