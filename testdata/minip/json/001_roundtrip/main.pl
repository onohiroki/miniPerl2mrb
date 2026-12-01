use strict;
use warnings;
use JSON::PP;
my $j = JSON::PP->new;
my $data = { a => 1, b => [2, 3], c => "x" };
my $text = $j->encode($data);
my $copy = $j->decode($text);
print $copy->{a}, "|", $copy->{b}[1], "|", $copy->{c}, "\n";
