use strict;
use warnings;

my $x = 1;
print(($x ? "yes" : "no"), "\n");
print((0 || "or"), "\n");
print((1 && "and"), "\n");
my $u;
print(($u // "def"), "\n");
print((0 // "def"), "\n");
my $a = (1 and 2);
print "$a\n";
my $b = (0 or 3);
print "$b\n";
my $c = (not 0);
print "$c\n";
