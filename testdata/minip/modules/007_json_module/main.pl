use strict;
use warnings;
use JSON::PP;
my $j = JSON::PP->new;
my $s = $j->encode({ a => 1 });
my $d = $j->decode($s);
print $d->{a}, "\n";
