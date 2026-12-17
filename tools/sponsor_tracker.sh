#!/usr/bin/env bash
# Sponsor outreach tracker. Input TSV: name<TAB>stage<TAB>days_since_pitch<TAB>fit(1-3)
# Stages: researched pitched replied booked signed closed
# Output TSV: name<TAB>next_action<TAB>due_in_days  (negative = overdue)
set -euo pipefail
awk -F"\t" '
  /^#/ || NF<4 {next}
  {
    name=$1; stage=$2; days=$3; fit=$4; action=""; due=""
    if (stage=="researched")      {action="pitch"; due=0}
    else if (stage=="pitched" && days>=10) {action="final_follow_up_then_close"; due=10-days}
    else if (stage=="pitched" && days>=4)  {action="follow_up_1"; due=4-days}
    else if (stage=="pitched")    {action="wait"; due=4-days}
    else if (stage=="replied")    {action="send_proposal"; due=1}
    else if (stage=="booked")     {action="send_contract"; due=2}
    else if (stage=="signed")     {action="invoice_and_renewal_check"; due=30}
    else if (stage=="closed")     {action="repitch_in_90_days"; due=90-days}
    else {action="unknown_stage"; due=0}
    printf "%s\t%s\t%d\t%d\n", name, action, due, fit
  }' "${1:--}" | sort -t"$(printf '\t')" -k3,3n -k4,4nr
