use strict;
use warnings;
use Data::Dumper;
my $data = { list => [ { name => "a" }, { name => "b" } ] };
my $copy = Data::Dumper::Load(Dumper($data));
print $copy->{list}[1]{name}, "\n";
