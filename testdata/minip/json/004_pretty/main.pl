use strict;
use warnings;
use JSON::PP;
my $j = JSON::PP->new->pretty;
my $text = $j->encode({ a => 1, b => [2, 3] });
my $copy = JSON::PP->new->decode($text);
print $copy->{a}, "|", $copy->{b}[1], "\n";
