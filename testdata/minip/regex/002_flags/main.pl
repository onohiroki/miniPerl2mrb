use strict;
use warnings;

my $s = "abc\nABC";
print(($s =~ /abc/i) ? "i\n" : "noi\n");
print(($s =~ /^ABC$/m) ? "m\n" : "nom\n");
my $d = "a\nb";
print(($d =~ /a.b/s) ? "s\n" : "nos\n");
my $x = "a b";
print(($x =~ /a \s+ b/x) ? "x\n" : "nox\n");
