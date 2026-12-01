use strict;
use warnings;
use Data::Dumper;
$Data::Dumper::Purity = 1;
my $shared = { s => 1 };
my $data = { a => $shared, b => $shared };
my $copy = Data::Dumper::Load(Dumper($data));
$copy->{a}{s} = 9;
print $copy->{b}{s}, "\n";
