use strict;
use warnings;

sub wa { return wantarray ? "list" : "scalar"; }
my @a = wa();
my $s = wa();
print join(",", @a), "|", $s, "\n";

sub empty { return; }
print defined(scalar(empty())) ? "defined" : "undef", "\n";

my $seen;
sub wv { $seen = defined(wantarray) ? (wantarray ? "list" : "scalar") : "void"; }
wv();
print "$seen\n";
