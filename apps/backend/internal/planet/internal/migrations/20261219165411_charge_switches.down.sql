UPDATE rule_sets
SET rules = rules #- '{charges,refill,off}' #- '{charges,shield,off}' #- '{charges,virus,off}'
                  #- '{charges,mine,off}' #- '{charges,trap,off}';
