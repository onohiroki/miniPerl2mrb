use strict;
use warnings;
use JSON::PP;
my $j = JSON::PP->new->allow_nonref;
print $j->encode(42), "|", $j->decode('42'), "\n";
