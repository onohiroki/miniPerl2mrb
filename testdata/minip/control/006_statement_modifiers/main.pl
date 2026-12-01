use strict;
use warnings;

my $i = 0;
print "$i\n" if $i == 0;
print "$i\n" unless $i == 1;
$i++ while $i < 3;
print "$i\n";
$i-- until $i == 0;
print "$i\n";
print $_ for (1..3);
print "\n";
