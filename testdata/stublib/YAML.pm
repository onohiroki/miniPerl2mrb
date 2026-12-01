package YAML;

use strict;
use warnings;

# Test stub, not an implementation of YAML.
# Dump/Load use Data::Dumper so that both system Perl and miniPerl exercise
# the same data model. MiniPerl's Data::Dumper::Load is a data parser, not eval.
use Data::Dumper ();

our $UseAliases = 0;

sub Dump {
    my ($data) = @_;
    return Data::Dumper::Dumper($data);
}

sub Load {
    my ($text) = @_;
    return Data::Dumper::Load($text);
}

sub LoadFile {
    die "YAML::LoadFile is not available in miniPerl tests (no file I/O)";
}

1;
