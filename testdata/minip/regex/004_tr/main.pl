use strict;
use warnings;

my $s = "abcABC";
my $n = ($s =~ tr/a-z/A-Z/);
print "$s|$n\n";

my $t = "aabbcc";
$t =~ tr/a-c//s;
print "$t\n";

my $u = "abc";
$u =~ tr/abc//d;
print "[$u]\n";
