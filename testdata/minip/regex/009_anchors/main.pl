use strict;
use warnings;

my $s = "abc\ndef\n";
print(($s =~ /^abc$/) ? "plain\n" : "noplain\n");
print(($s =~ /^abc$/m) ? "m\n" : "nom\n");
print(($s =~ /\Aabc/) ? "A\n" : "noA\n");
print(($s =~ /def\n\z/) ? "z\n" : "noz\n");
print(($s =~ /def\n\Z/) ? "Z\n" : "noZ\n");
