use strict;
use warnings;
use utf8;
use JSON::PP;
my $data = { name => "日本語" };
my $text = JSON::PP->new->utf8->encode($data);
my $copy = JSON::PP->new->utf8->decode($text);
my $n = length($copy->{name});
print "$n\n";
