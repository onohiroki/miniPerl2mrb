my $h = { a => 1, b => 2 };
print "$h->{a}:$h->{b}\n";
my $a = [10, 20, 30];
print "$a->[0],$a->[2]\n";
my $nested = { x => [5, 6], y => { z => 7 } };
print "$nested->{x}->[1]\n";
print "$nested->{y}->{z}\n";
print "v=$h->{a}!\n";
