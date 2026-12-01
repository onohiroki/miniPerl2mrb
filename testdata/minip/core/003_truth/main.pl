use strict;
use warnings;

my @vals = (undef, "", "0", "0.0", 0, 0.0, 1, "1", "abc");
for my $v (@vals) { print(($v ? "T" : "F")); }
print "\n";
print((!"" ? "T" : "F"), (!0 ? "T" : "F"), ("0" || "fallback"), "\n");
my $u;
print(defined($u) ? "defined" : "undef", "\n");
my $d = $u // "default";
print "$d\n";
my $z;
$z //= 5;
print "$z\n";
$z //= 9;
print "$z\n";
