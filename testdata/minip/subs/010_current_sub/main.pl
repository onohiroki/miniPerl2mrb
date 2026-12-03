use feature 'current_sub';
sub f {
  my ($n) = @_;
  return 1 if $n <= 1;
  return $n * __SUB__->($n - 1);
}
print f(5), "\n";

my $g = sub {
  my ($n) = @_;
  return 1 if $n <= 1;
  return $n * __SUB__->($n - 1);
};
print $g->(6), "\n";
