use strict;
use warnings;

my $s = "aaaa";
print(($s =~ /a{2,3}/) ? "greedy\n" : "no\n");
print(($s =~ /a{2,3}?/) ? "lazy\n" : "no\n");
print(($s =~ /a++/) ? "poss\n" : "no\n");
my $t = "abcabc";
print(($t =~ /(abc)+/) ? "group\n" : "no\n");
