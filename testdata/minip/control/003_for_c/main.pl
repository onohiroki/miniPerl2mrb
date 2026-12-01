use strict;
use warnings;

for (my $i = 0; $i < 3; $i++) { print $i; }
print "\n";
my $sum = 0;
for (my $i = 1; $i <= 3; $i++) { $sum += $i; }
print "$sum\n";
for (;;) { last; }
print "done\n";
