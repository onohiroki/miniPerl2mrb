use strict;
use warnings;
use Data::Dumper;
$Data::Dumper::Purity = 1;
my $data = { name => "c" };
$data->{self} = $data;
my $copy = Data::Dumper::Load(Dumper($data));
print ref($copy), "|", (($copy->{self} == $copy) ? "same" : "diff"), "\n";
