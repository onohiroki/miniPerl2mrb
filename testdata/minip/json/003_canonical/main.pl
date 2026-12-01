use strict;
use warnings;
use JSON::PP;
my $j = JSON::PP->new->canonical;
my $text = $j->encode({ b => 2, a => 1 });
print $text, "\n";
