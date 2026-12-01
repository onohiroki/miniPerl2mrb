use strict;
use warnings;
use JSON::PP;
my $data = { list => [ { name => "a" }, { name => "b" } ] };
my $copy = JSON::PP->new->decode(JSON::PP->new->encode($data));
print $copy->{list}[1]{name}, "\n";
