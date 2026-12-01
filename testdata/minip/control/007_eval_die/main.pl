use strict;
use warnings;

my $r = eval { die "boom\n" };
print defined($r) ? "defined\n" : "undef\n";
print $@;
my $ok = eval { 1 + 1 };
print "$ok|", ($@ eq "" ? "empty" : "notempty"), "\n";
eval { die "x" };
print(($@ =~ /x/) ? "caught\n" : "missed\n");
