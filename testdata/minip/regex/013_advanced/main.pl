use strict;
use warnings;

my $s = "2024-11-30";
if ($s =~ /(?<year>\d{4})-(?<month>\d{2})-(?<day>\d{2})/) {
    print "$1-$2-$3\n";
}
my $t = "abcabc";
print(($t =~ /(abc)\1/) ? "backref\n" : "nobackref\n");
print(($t =~ /(?<x>abc)\k<x>/) ? "namedbackref\n" : "nonamed\n");
my $u = "aaaa";
print(($u =~ /(?>a+)b?/) ? "atomic\n" : "noatomic\n");
my $w = "ab";
print(($w =~ /(a)(?(1)b|c)/) ? "cond\n" : "nocond\n");
my $v = "abc123";
print(($v =~ /[[:alpha:]]+[[:digit:]]+/) ? "posix\n" : "noposix\n");
my $x = "abc 123";
print(($x =~ /\babc\b/) ? "boundary\n" : "noboundary\n");
print(("ABC" =~ /(?i:abc)/) ? "inlinei\n" : "noinlinei\n");
print(("a b" =~ /(?x:a \s+ b)/) ? "inlinex\n" : "noinlinex\n");
