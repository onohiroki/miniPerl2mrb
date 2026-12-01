use strict;
use warnings;

my $x = 2;
if ($x == 1) { print "one\n"; }
elsif ($x == 2) { print "two\n"; }
else { print "other\n"; }
print "mod\n" if $x == 2;
print "unless\n" unless $x == 1;
my $y = 0;
print "zero\n" unless $y;
