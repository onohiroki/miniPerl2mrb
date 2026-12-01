use strict;
use warnings;

my $s = "abcdef";
print substr($s, 1, 3), "|", index($s, "cd"), "|", rindex($s, "c"), "|", length($s), "\n";
my $x = "abc\n";
my $n = chomp($x);
print "$n|$x\n";
my $y = "abc";
my $c = chop($y);
print "$c|$y\n";
print chr(65), "|", ord("A"), "|", hex("ff"), "|", oct("10"), "\n";
print uc("ab"), "|", lc("CD"), "|", ucfirst("ef"), "|", lcfirst("GH"), "\n";
