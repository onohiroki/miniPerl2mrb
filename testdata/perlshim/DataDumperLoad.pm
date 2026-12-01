package Data::Dumper;

use strict;
use warnings;

# Test-only shim for system Perl. MiniPerl has a built-in Data::Dumper::Load
# that parses the Data::Dumper data grammar without eval. This shim lets the
# same test source run on system Perl, where Load does not exist.
use Data::Dumper ();

our ($VAR1, $VAR2, $LENS_DATA);

sub Load {
    my ($text) = @_;
    my $value = eval $text;
    die $@ if $@;
    return $VAR1 if defined $VAR1;
    return $value;
}

sub LoadVars {
    my ($text) = @_;
    my $value = eval $text;
    die $@ if $@;
    my %vars;
    $vars{VAR1}      = $VAR1      if defined $VAR1;
    $vars{VAR2}      = $VAR2      if defined $VAR2;
    $vars{LENS_DATA} = $LENS_DATA if defined $LENS_DATA;
    $vars{_value}    = $value;
    return \%vars;
}

1;
